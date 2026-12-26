package web_test

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/rawizhere/pabochan/internal/identity"
	"github.com/rawizhere/pabochan/internal/store/storetest"
)

// person sends the headers of a real browser from its own address.
type person struct{ address string }

func (p person) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	for name, value := range map[string]string{
		"X-Address": p.address, "Accept-Language": "ru", "Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "cors",
		"User-Agent": "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0.0.0 Safari/537.36",
	} {
		r.Header.Set(name, value)
	}
	return http.DefaultTransport.RoundTrip(r)
}

func adaptiveSite(t *testing.T) site {
	settings := storetest.Relaxed()
	settings.Captcha, settings.AdaptiveCaptcha = true, true
	return newSite(t, settings)
}

func (s site) person(address string) browser {
	b := s.browser()
	b.http.Transport = person{address}
	return b
}

func stamp(age time.Duration) string {
	return identity.NewHasher(strings.Repeat("s", 32)).Stamp(time.Now().Add(-age))
}

const captchaShown = `src="/captcha/id.png"`

func TestAdaptiveCaptchaLeavesPeopleAlone(t *testing.T) {
	b := adaptiveSite(t).person("198.51.100.1")
	p := b.get("/kpop/")
	field := regexp.MustCompile(`name="form_ts" value="([^"]+)"`).FindStringSubmatch(p.body)
	if field == nil || strings.Contains(p.body, captchaShown) {
		t.Fatalf("form_ts %q, or a captcha for a new visitor", field)
	}
	time.Sleep(1600 * time.Millisecond)
	status, op := b.post("/kpop/", nil, "subject", "s", "body", "привет", "form_ts", field[1])
	if status != http.StatusCreated {
		t.Fatalf("thread: %d %+v", status, op)
	}
	path := fmt.Sprintf("/kpop/%d", op.ID)
	broken := map[string][]byte{"a.jpg": []byte("not a picture")}
	if status, a := b.post(path, broken, "body", "ответ", "form_ts", field[1]); a.Error == "" || a.Captcha != "" {
		t.Fatalf("bad file: %d %+v", status, a)
	}
	if status, a := b.post(path, nil, "body", "ответ", "form_ts", field[1]); status != http.StatusCreated {
		t.Errorf("the same text after a failed upload: %d %+v", status, a)
	}
}

func TestAdaptiveCaptchaStopsSuspiciousPosts(t *testing.T) {
	s := adaptiveSite(t)
	_, op := s.person("192.0.2.1").post("/kpop/", nil, "subject", "s", "body", "b", "form_ts", stamp(time.Minute))
	path := fmt.Sprintf("/kpop/%d", op.ID)
	good := stamp(time.Minute)
	for n, bad := range [][]string{
		{"body", "honeypot", "form_ts", good, "website", "x"},
		{"body", "no stamp"},
		{"body", "forged", "form_ts", good + "x"},
		{"body", "too fast", "form_ts", stamp(0)},
		{"body", "old", "form_ts", stamp(25 * time.Hour)},
		{"body", "Купи  слона", "form_ts", good},
	} {
		t.Run(bad[1], func(t *testing.T) {
			// Five networks stay below the panic limit.
			b := s.person(fmt.Sprintf("198.51.%d.%d", n%5, n+1))
			b.t = t
			if bad[1] == "Купи  слона" {
				if status, a := s.person("198.51.0.99").post(path, nil, "body", "купи слона", "form_ts", good); status != http.StatusCreated {
					t.Fatalf("first copy: %d %+v", status, a)
				}
			}
			if status, a := b.post(path, nil, bad...); status != http.StatusUnprocessableEntity || a.Captcha == "" {
				t.Fatalf("not stopped: %d %+v", status, a)
			}
			if !strings.Contains(b.get(path).body, captchaShown) {
				t.Error("the page does not show the captcha")
			}
			if status, a := b.post(path, nil, "body", "clean "+bad[1], "form_ts", good); a.Captcha == "" {
				t.Fatalf("the challenge was forgotten: %d %+v", status, a)
			}
			if status, a := b.post(path, nil, append(bad, "captcha", "ok", "captcha_id", "id")...); status != http.StatusCreated {
				t.Fatalf("solved: %d %+v", status, a)
			}
			if strings.Contains(b.get(path).body, captchaShown) {
				t.Error("the captcha stays after the answer")
			}
			if status, a := b.post(path, nil, "body", "next "+bad[1], "form_ts", good); status != http.StatusCreated {
				t.Errorf("after the answer: %d %+v", status, a)
			}
		})
	}
	if strings.Contains(s.person("192.0.2.50").get(path).body, captchaShown) {
		t.Fatal("a stranger got a captcha before the attack")
	}
	s.person("203.0.113.1").post(path, nil, "body", "one more network")
	if !strings.Contains(s.person("192.0.2.50").get(path).body, captchaShown) {
		t.Error("no captcha for everybody during the attack")
	}
}

func TestAdaptiveCaptchaRespectsTheMainSwitch(t *testing.T) {
	settings := storetest.Relaxed()
	settings.AdaptiveCaptcha = true
	if status, a := newSite(t, settings).browser().post("/kpop/", nil, "subject", "s", "body", "b"); status != http.StatusCreated {
		t.Errorf("captcha is off: %d %+v", status, a)
	}
}

func TestAdaptiveCaptchaForgetsFailedRooms(t *testing.T) {
	settings := storetest.Relaxed()
	settings.Captcha, settings.AdaptiveCaptcha, settings.Rooms = true, true, true
	b := newSite(t, settings).person("198.51.100.1")
	for try := range 2 {
		status, a := b.post("/rooms/", nil, "subject", "s", "link", "https://youtu.be/"+longVideo, "max_seconds", "600", "form_ts", stamp(time.Minute))
		if status != http.StatusUnprocessableEntity || a.Error == "" || a.Captcha != "" {
			t.Fatalf("try %d: %d %+v", try, status, a)
		}
	}
}

func TestHoneypotWithoutAdaptiveCaptcha(t *testing.T) {
	b := newSite(t, storetest.Relaxed()).browser()
	if status, a := b.post("/kpop/", nil, "subject", "s", "body", "b", "website", "x"); status != http.StatusUnprocessableEntity || a.Error != "Не удалось отправить пост." {
		t.Errorf("not refused: %d %+v", status, a)
	}
}
