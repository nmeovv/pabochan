package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/a-h/templ"

	"github.com/rawizhere/pabochan/internal/board"
	"github.com/rawizhere/pabochan/internal/web/view"
)

const homeReleases = 6

func (s *Server) releasesOnly(next handler) handler {
	return func(w http.ResponseWriter, r *http.Request, v *visitor) error {
		if !s.Store.Settings().Releases {
			return board.ErrNotFound
		}
		return next(w, r, v)
	}
}

func (s *Server) releasesSlash(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	http.Redirect(w, r, "/releases/", http.StatusFound)
	return nil
}

func (s *Server) releases(w http.ResponseWriter, r *http.Request, v *visitor) error {
	today := board.KoreanToday()
	f, err := board.ParseReleaseFilter(r.URL.Query(), today)
	if err != nil {
		return err
	}
	build := func(ctx context.Context) (templ.Component, error) {
		artists, err := s.Store.ReleaseArtists(ctx)
		if err != nil {
			return nil, err
		}
		artists = slices.DeleteFunc(artists, func(a board.ReleaseArtist) bool { return !a.Enabled })
		if f.ArtistID != 0 && !slices.ContainsFunc(artists, func(a board.ReleaseArtist) bool { return a.ID == f.ArtistID }) {
			return nil, board.ErrNotFound
		}
		years, err := s.Store.ReleaseYears(ctx)
		if err != nil {
			return nil, err
		}
		found, err := s.Store.Releases(ctx, f)
		return view.ReleaseList(f, years, artists, found, today), err
	}
	var html templ.Component
	if f.Query != "" {
		err = s.boundedSearch(r.Context(), v, func(ctx context.Context) (err error) {
			html, err = build(ctx)
			return err
		})
	} else {
		key := fmt.Sprintf("releases/%d/%d/%d/%s", f.Year, f.Month, f.ArtistID, today.Format(time.DateOnly))
		var list fragment
		list, err = s.fragment(r.Context(), key, func(ctx context.Context) (fragment, templ.Component, error) {
			html, err := build(ctx)
			return fragment{}, html, err
		})
		html = list.html
	}
	if err != nil {
		return err
	}
	status, err := s.Store.CalendarStatus(r.Context())
	if err != nil {
		return err
	}
	p := s.page(v, view.Translate(v.lang, "Releases"))
	p.Description = view.Translate(v.lang, "K-pop releases by date: albums, singles and pre-releases.")
	p.Current = "releases"
	return s.show(w, r, http.StatusOK, view.Releases(p, status, html))
}

func (s *Server) upcomingReleases(ctx context.Context) (templ.Component, error) {
	settings := s.Store.Settings()
	if !settings.Releases || !settings.ReleasesHome {
		return nil, nil
	}
	today := board.KoreanToday()
	f, err := s.fragment(ctx, "releases/home/"+today.Format(time.DateOnly), func(ctx context.Context) (fragment, templ.Component, error) {
		found, err := s.Store.NextReleases(ctx, today, homeReleases)
		return fragment{pages: len(found)}, view.ReleaseCards(found, today, false), err
	})
	if err != nil || f.pages == 0 {
		return nil, err
	}
	return f.html, nil
}

func (s *Server) releaseCoverFile(r *http.Request) (mediaFile, error) {
	if !s.Store.Settings().Releases {
		return mediaFile{}, board.ErrNotFound
	}
	name := r.PathValue("name")
	path, err := s.Library.Cover(name)
	if err != nil {
		return mediaFile{}, err
	}
	return openMediaFile(path, name, true)
}

func (s *Server) staffReleases(w http.ResponseWriter, r *http.Request, v *visitor) error {
	return s.showStaffReleases(w, r, v, s.Store.Settings().ReleaseSettings, "")
}

func (s *Server) showStaffReleases(w http.ResponseWriter, r *http.Request, v *visitor, settings board.ReleaseSettings, message string) error {
	artists, err := s.Store.ReleaseArtists(r.Context())
	if err != nil {
		return err
	}
	status, err := s.Store.ReleaseStatus(r.Context())
	if err != nil {
		return err
	}
	code := http.StatusOK
	if message != "" {
		code = http.StatusUnprocessableEntity
	}
	return s.show(w, r, code, view.StaffReleases(s.page(v, "Releases"), settings, artists, status, s.Releases.Running(), message))
}

func (s *Server) saveReleaseSettings(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := r.ParseForm(); err != nil {
		return err
	}
	next := s.Store.Settings()
	board.ReadForm(r.PostForm.Get, &next.ReleaseSettings)
	started := next.Releases && !s.Store.Settings().Releases
	err := s.Store.SaveSettings(r.Context(), v.staff, next)
	if invalid, ok := errors.AsType[board.Invalid](err); ok {
		return s.showStaffReleases(w, r, v, next.ReleaseSettings, invalid.Error())
	}
	if err != nil {
		return err
	}
	if started {
		s.Releases.Refresh()
	}
	return seeOther(w, r, "/staff/releases")
}

func (s *Server) saveReleaseArtists(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := r.ParseForm(); err != nil {
		return err
	}
	shown, enabled := formIDs(r.PostForm["shown"]), formIDs(r.PostForm["artist"])
	switch r.PostForm.Get("all") {
	case "on":
		enabled = shown
	case "off":
		enabled = []int64{}
	}
	if err := s.Store.SetReleaseArtists(r.Context(), v.staff, shown, enabled); err != nil {
		return err
	}
	s.Releases.Refresh()
	return seeOther(w, r, "/staff/releases#artists")
}

func (s *Server) checkReleases(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	s.Releases.Refresh()
	return seeOther(w, r, "/staff/releases")
}

func formIDs(values []string) []int64 {
	ids := make([]int64, 0, len(values))
	for _, v := range values {
		if id, err := strconv.ParseInt(v, 10, 64); err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}
