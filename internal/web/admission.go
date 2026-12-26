package web

import (
	"context"
	"net/http"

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

func (d *admission) admit(r *http.Request, v *visitor, b board.Board, newThread bool, body string) (passOptional bool, err error) {
	settings := d.store.Settings()
	if v.staff.RoleOn(b.Slug) >= board.Janitor || !settings.Captcha {
		return false, nil
	}
	a := &attempt{
		actor: string(v.actor), subnet: string(v.subnet), poster: string(v.poster),
		text: textKey(d.hasher, body), thread: newThread, newcomer: v.newcomer,
	}
	if answer := r.PostFormValue("captcha"); answer != "" {
		if !d.captcha.Verify(r.PostFormValue("captcha_id"), answer) {
			return false, wrongCaptcha
		}
		if err := d.store.GrantPass(r.Context(), v.poster); err != nil {
			return false, err
		}
		if settings.Adaptive() {
			a.pass, v.attempt = true, a
			d.risk.solved(a)
		}
		return false, nil
	}
	if a.pass, err = d.store.HasPass(r.Context(), v.poster, newThread); err != nil {
		return false, err
	}
	if !settings.Adaptive() {
		if !a.pass {
			return false, board.ErrCaptchaNeeded
		}
		return false, nil
	}
	reasons, score := formRisk(r, d.hasher, a)
	if !d.risk.admit(a, reasons, score) {
		return false, board.ErrCaptchaNeeded
	}
	v.attempt = a
	return !a.pass, nil
}

func (d *admission) release(v *visitor) { d.risk.forget(v.attempt) }
