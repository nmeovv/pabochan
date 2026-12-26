package web

import (
	"log/slog"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rawizhere/kpmchan/internal/identity"
)

const (
	riskLimit     = 3
	challengeTime = 15 * time.Minute

	minDwell    = 1500 * time.Millisecond
	maxStampAge = 24 * time.Hour

	burstWindow  = 3 * time.Minute
	replyWeight  = 1
	threadWeight = 7
	actorBurst   = 20
	subnetBurst  = 60

	panicWindow      = 2 * time.Minute
	panicTime        = 15 * time.Minute
	panicThreads     = 8
	panicChallenges  = 6
	panicNewcomers   = 15
	maxHeaderPenalty = 2
)

// attempt is one post on its way to the board. All its keys are keyed hashes.
type attempt struct {
	at                    time.Time
	actor, subnet, poster string
	text                  string
	thread                bool
	newcomer              bool
	pass                  bool
}

func (a *attempt) weight() int {
	switch {
	case a.pass:
		return 0
	case a.thread:
		return threadWeight
	}
	return replyWeight
}

type signalKind int

const (
	newThread signalKind = iota
	challenge
	newcomer
)

type signal struct {
	kind   signalKind
	subnet string
}

// risk decides who has to solve a captcha while the adaptive mode is on.
type risk struct {
	mu         sync.Mutex
	recent     []*attempt
	challenged map[string]time.Time
	signals    map[signal]time.Time
	panicUntil time.Time
}

func newRisk() *risk {
	return &risk{challenged: map[string]time.Time{}, signals: map[signal]time.Time{}}
}

// admit remembers the attempt and lets it through, or tells that it needs a captcha.
func (k *risk) admit(a *attempt, reasons []string, score int) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	now := time.Now()
	k.sweep(now)

	repeated, byActor, bySubnet := false, a.weight(), a.weight()
	for _, old := range k.recent {
		if old.actor == a.actor {
			byActor += old.weight()
		}
		if old.subnet == a.subnet {
			bySubnet += old.weight()
		}
		repeated = repeated || a.text != "" && old.text == a.text && (old.actor == a.actor || old.subnet == a.subnet)
	}
	if repeated {
		score, reasons = score+3, append(reasons, "duplicate")
	}
	if !a.pass && (byActor > actorBurst || bySubnet > subnetBurst) {
		score, reasons = score+3, append(reasons, "burst")
	}
	if score >= riskLimit {
		k.challenged[a.actor] = now.Add(challengeTime)
		k.challenged[a.poster] = now.Add(challengeTime)
		slog.Info("captcha challenge", "score", score, "reasons", reasons)
	}

	suspicious := k.isChallenged(now, a.actor, a.poster)
	if suspicious {
		k.signals[signal{challenge, a.subnet}] = now
	}
	if a.thread && !a.pass {
		k.signals[signal{newThread, a.subnet}] = now
	}
	if a.newcomer {
		k.signals[signal{newcomer, a.subnet}] = now
	}
	k.watch(now)

	if suspicious || !a.pass && now.Before(k.panicUntil) {
		return false
	}
	k.remember(a, now)
	return true
}

// watch counts networks, not addresses, so one IPv6 customer cannot turn the captcha on for everybody.
func (k *risk) watch(now time.Time) {
	var count [3]int
	for s := range k.signals {
		count[s.kind]++
	}
	if count[newThread] < panicThreads && count[challenge] < panicChallenges && count[newcomer] < panicNewcomers {
		return
	}
	if !now.Before(k.panicUntil) {
		slog.Warn("captcha for everybody", "threads", count[newThread], "challenges", count[challenge], "newcomers", count[newcomer])
	}
	k.panicUntil = now.Add(panicTime)
}

func (k *risk) sweep(now time.Time) {
	k.recent = slices.DeleteFunc(k.recent, func(a *attempt) bool { return now.Sub(a.at) >= burstWindow })
	maps.DeleteFunc(k.challenged, func(_ string, until time.Time) bool { return !now.Before(until) })
	maps.DeleteFunc(k.signals, func(_ signal, at time.Time) bool { return now.Sub(at) >= panicWindow })
}

func (k *risk) remember(a *attempt, now time.Time) {
	a.at = now
	k.recent = append(k.recent, a)
}

func (k *risk) isChallenged(now time.Time, keys ...string) bool {
	return slices.ContainsFunc(keys, func(key string) bool { return now.Before(k.challenged[key]) })
}

// solved ends the challenge of an attempt that came with the right answer.
func (k *risk) solved(a *attempt) {
	k.mu.Lock()
	defer k.mu.Unlock()
	delete(k.challenged, a.actor)
	delete(k.challenged, a.poster)
	k.remember(a, time.Now())
}

// forget drops an attempt that did not become a post, so sending it again is not a duplicate.
func (k *risk) forget(a *attempt) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.recent = slices.DeleteFunc(k.recent, func(old *attempt) bool { return old == a })
}

// state tells whether this visitor must solve a captcha, and whether everybody without a pass must.
func (k *risk) state(v *visitor) (challenged, panicking bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	now := time.Now()
	return k.isChallenged(now, string(v.actor), string(v.poster)), now.Before(k.panicUntil)
}

// formRisk scores what the request itself shows.
func formRisk(r *http.Request, hasher identity.Hasher, a *attempt) (reasons []string, score int) {
	if r.PostFormValue("website") != "" {
		reasons, score = append(reasons, "honeypot"), score+3
	}
	if made, ok := freshStamp(hasher, r.PostFormValue("form_ts")); !ok || time.Since(made) < minDwell {
		reasons, score = append(reasons, "form_ts"), score+3
	}
	if a.thread && a.newcomer {
		reasons, score = append(reasons, "no_cookie"), score+1
	}
	if n := headerRisk(r.Header); n > 0 {
		reasons, score = append(reasons, "headers"), score+n
	}
	return reasons, score
}

func freshStamp(hasher identity.Hasher, stamp string) (time.Time, bool) {
	made, ok := hasher.ReadStamp(stamp)
	return made, ok && time.Since(made) < maxStampAge
}

var (
	scriptedAgent = regexp.MustCompile(`(?i)curl|wget|python|go-http-client|okhttp|java/|libwww|scrapy|aiohttp|axios|node-fetch|undici|headless|phantomjs`)
	browserAgent  = regexp.MustCompile(`(Chrome|Firefox|Version)/(\d+)`)
	// The first versions that send Sec-Fetch-Site. Safari writes its own version after "Version/".
	fetchMetadata = map[string]int{"Chrome": 80, "Firefox": 90, "Version": 17}
)

func headerRisk(h http.Header) int {
	score, agent := 0, h.Get("User-Agent")
	if agent == "" || scriptedAgent.MatchString(agent) {
		score++
	}
	if h.Get("Accept-Language") == "" {
		score++
	}
	if m := browserAgent.FindStringSubmatch(agent); m != nil {
		version, _ := strconv.Atoi(m[2])
		mode := h.Get("Sec-Fetch-Mode")
		if version >= fetchMetadata[m[1]] && (h.Get("Sec-Fetch-Site") != "same-origin" || mode != "cors" && mode != "navigate") {
			score++
		}
	}
	return min(score, maxHeaderPenalty)
}

// textKey ignores case and spacing, the cheapest ways to vary a repeated post.
func textKey(hasher identity.Hasher, body string) string {
	words := strings.Fields(strings.ToLower(body))
	if len(words) == 0 {
		return ""
	}
	return string(hasher.Text(strings.Join(words, " ")))
}
