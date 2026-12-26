package web

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/rawizhere/pabochan/internal/board"
	"github.com/rawizhere/pabochan/internal/web/view"
)

const searchTimeout = 3 * time.Second

// boundedSearch limits how often a visitor searches, how many searches run at once and how long one takes.
func (s *Server) boundedSearch(ctx context.Context, v *visitor, find func(context.Context) error) error {
	if !s.searches.allow(v.actor) {
		return tooManyRequests
	}
	ctx, cancel := context.WithTimeout(ctx, searchTimeout)
	defer cancel()
	leave, err := s.builds.enter(ctx)
	if err != nil {
		return err
	}
	defer leave()
	err = find(ctx)
	if errors.Is(err, context.DeadlineExceeded) {
		return board.Invalid("Поиск занял слишком много времени. Уточните запрос.")
	}
	return err
}

func (s *Server) search(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if !s.Store.Settings().Search {
		return board.ErrNotFound
	}
	values := r.URL.Query()
	q := strings.TrimSpace(values.Get("q"))
	if !utf8.ValidString(q) || strings.ContainsRune(q, 0) || utf8.RuneCountInString(q) > 120 {
		return board.Invalid("Запрос длиннее 120 символов.")
	}
	p := s.page(v, view.Translate(v.lang, "Поиск"))
	scope := values.Get("scope")
	if scope == "" {
		scope = board.All
	}
	var threadID, before int64
	if values.Has("thread") {
		id, err := strconv.ParseInt(values.Get("thread"), 10, 64)
		if err != nil || id < 1 {
			return board.ErrNotFound
		}
		t, err := s.Store.ThreadInfo(r.Context(), id)
		if err != nil {
			return err
		}
		if _, err = s.findBoard(v, t.Board); err != nil {
			return err
		}
		p.ThreadID = id
		if scope == "thread" {
			threadID = id
			p.Current = t.Board
		}
	}
	if threadID == 0 {
		b, err := s.boardOrAll(v, scope)
		if err != nil {
			return err
		}
		p.Current = b.Slug
	}
	if values.Has("before") {
		id, err := strconv.ParseInt(values.Get("before"), 10, 64)
		if err != nil || id < 1 {
			return board.ErrNotFound
		}
		before = id
	}
	var hits []board.SearchHit
	var next string
	if q != "" {
		err := s.boundedSearch(r.Context(), v, func(ctx context.Context) (err error) {
			hits, err = s.Store.Search(ctx, p.Current, threadID, before, q)
			return err
		})
		if err != nil {
			return err
		}
		if len(hits) > board.SearchPageSize {
			hits = hits[:board.SearchPageSize]
			values.Set("before", strconv.FormatInt(hits[len(hits)-1].PostID, 10))
			next = "/posts/search?" + values.Encode()
		}
	}
	return s.show(w, r, http.StatusOK, view.Search(p, scope, q, hits, next))
}
