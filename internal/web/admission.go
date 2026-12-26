package web

import (
	"context"
	"net/http"
	"time"

	"github.com/rawizhere/pabochan/internal/board"
	"github.com/rawizhere/pabochan/internal/identity"
	"github.com/rawizhere/pabochan/internal/store"
)

const wrongCaptcha = board.Invalid("Капча введена неверно.")

type admission struct {
	store   *store.Store
	captcha Captcha
	hasher  identity.Hasher
	risk    *risk
}

func (d *admission) challenge(ctx context.Context, v *visitor, b board.Board, newThread bool) (string, error) {
	settings := d.store.Settings()
	if v.staff.RoleOn(b.Slug) >= board.Janitor {
		return "", nil
	}
	needed, challenged := settings.Captcha, false
	if settings.Adaptive() {
		challenged, needed = d.risk.state(v)
	}
	if needed && !challenged && v.poster != nil {
		has, err := d.store.HasPass(ctx, v.poster, newThread)
		if err != nil {
			return "", err
		}
		needed = !has
	}
	if !needed && !challenged {
		return "", nil
	}
	return d.captcha.Issue(), nil
}

// admit returns the attempt it remembers. The caller must release it if the post is not created.
func (d *admission) admit(r *http.Request, v *visitor, b board.Board, newThread bool, body string) (passOptional bool, a *attempt, err error) {
	settings := d.store.Settings()
	if v.staff.RoleOn(b.Slug) >= board.Janitor || !settings.Captcha {
		return false, nil, nil
	}
	a = &attempt{
		actor: string(v.actor), subnet: string(v.subnet), poster: string(v.poster),
		text: textKey(d.hasher, body), thread: newThread, newcomer: v.newcomer,
	}
	if answer := r.PostFormValue("captcha"); answer != "" {
		if !d.captcha.Verify(r.PostFormValue("captcha_id"), answer) {
			return false, nil, wrongCaptcha
		}
		if err := d.store.GrantPass(r.Context(), v.poster); err != nil {
			return false, nil, err
		}
		if settings.Adaptive() {
			a.pass = true
			d.risk.solved(a)
			return false, a, nil
		}
		return false, nil, nil
	}
	if a.pass, err = d.store.HasPass(r.Context(), v.poster, newThread); err != nil {
		return false, nil, err
	}
	if !settings.Adaptive() {
		if !a.pass {
			return false, nil, board.ErrCaptchaNeeded
		}
		return false, nil, nil
	}
	reasons, score := d.score(r, a)
	if !d.risk.admit(a, reasons, score) {
		return false, nil, board.ErrCaptchaNeeded
	}
	return !a.pass, a, nil
}

func (d *admission) release(a *attempt) { d.risk.forget(a) }

// checkHoneypot refuses a form with the hidden field filled in. The adaptive captcha adds to the score instead.
func (d *admission) checkHoneypot(r *http.Request) error {
	if honeypotFilled(r) && !d.store.Settings().Adaptive() {
		return board.Invalid("Не удалось отправить пост.")
	}
	return nil
}

func honeypotFilled(r *http.Request) bool { return r.PostFormValue("website") != "" }

func (d *admission) score(r *http.Request, a *attempt) (reasons []string, score int) {
	if honeypotFilled(r) {
		reasons, score = append(reasons, "honeypot"), score+3
	}
	if made, ok := d.freshStamp(r); !ok || time.Since(made) < minDwell {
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

func (d *admission) newStamp() string { return d.hasher.Stamp(time.Now()) }

// stampAfterError keeps a fresh stamp, because a second try right after an error is not a bot in a hurry.
func (d *admission) stampAfterError(r *http.Request) string {
	if _, ok := d.freshStamp(r); ok {
		return r.PostFormValue("form_ts")
	}
	return d.newStamp()
}

func (d *admission) freshStamp(r *http.Request) (time.Time, bool) {
	made, ok := d.hasher.ReadStamp(r.PostFormValue("form_ts"))
	return made, ok && time.Since(made) < maxStampAge
}
