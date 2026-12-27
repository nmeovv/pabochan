package web

import (
	"testing"
	"time"

	"github.com/rawizhere/pabochan/internal/board"
	"github.com/rawizhere/pabochan/internal/web/view"
)

func TestVisitorErrors(t *testing.T) {
	const reason = "Too fast. Wait 72 s. UTC. Reason: %d"
	for _, tc := range []struct {
		err    error
		status int
		en, ru string
	}{
		{board.TooFast{Wait: 6 * time.Second}, 429, "Too fast. Wait 7 s.", "Слишком часто. Подождите 7 с."},
		{board.Limit("A poll must have between %d and %d options.", 3, 17), 422, "A poll must have between 3 and 17 options.", "В опросе должно быть от 3 до 17 вариантов."},
		{board.Banned{Ban: board.Ban{ExpiresAt: time.Unix(0, 0), Reason: reason}}, 403, "You are banned until 01.01.1970 00:00 UTC. Reason: " + reason, "Вы забанены до 01.01.1970 00:00 UTC. Причина: " + reason},
	} {
		for lang, want := range map[string]string{"en": tc.en, "ru": tc.ru} {
			if code, msg := explain(view.WithLang(t.Context(), lang), tc.err); code != tc.status || msg != want {
				t.Errorf("%s: got %d %q, want %d %q", lang, code, msg, tc.status, want)
			}
		}
	}
}
