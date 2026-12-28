package web

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/rawizhere/pabochan/internal/board"
	"github.com/rawizhere/pabochan/internal/live"
	"github.com/rawizhere/pabochan/internal/web/view"
)

const (
	heartbeat    = 25 * time.Second
	writeTimeout = 10 * time.Second
	mediaTimeout = 30 * time.Minute
	replayBatch  = 200
)

func (s *Server) visibleThread(r *http.Request, v *visitor) (board.Thread, error) {
	id, err := pathID(r, "thread")
	if err != nil {
		return board.Thread{}, err
	}
	thread, err := s.Store.ThreadInfo(r.Context(), id)
	if err != nil {
		return board.Thread{}, err
	}
	_, err = s.findBoard(v, thread.Board)
	return thread, err
}

func (s *Server) threadState(w http.ResponseWriter, r *http.Request, v *visitor) error {
	thread, err := s.visibleThread(r, v)
	if err != nil {
		return err
	}
	if !s.liveOn(thread.Board) {
		return board.ErrNotFound
	}
	raw := strings.Split(r.URL.Query().Get("ids"), ",")
	if len(raw) > replayBatch {
		return board.ErrNotFound
	}
	ids := make([]int64, len(raw))
	for i, value := range raw {
		ids[i], err = strconv.ParseInt(value, 10, 64)
		if err != nil || ids[i] <= 0 {
			return board.ErrNotFound
		}
	}
	posts, err := s.Store.ThreadState(r.Context(), thread.ID, ids)
	if err != nil {
		return err
	}
	type state struct {
		Counts []board.Reaction `json:"counts"`
		Poll   *board.Poll      `json:"poll,omitempty"`
	}
	result := make(map[int64]state, len(posts))
	for key, p := range posts {
		result[key] = state{p.Reactions, p.Poll}
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, r, http.StatusOK, result)
	return nil
}

// events streams new posts of a thread. A reconnecting browser first gets what it missed.
func (s *Server) events(w http.ResponseWriter, r *http.Request, v *visitor) error {
	t, err := s.visibleThread(r, v)
	if err != nil {
		return err
	}
	id := t.ID
	if !s.liveOn(t.Board) {
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
	after, err := strconv.ParseInt(firstSet(r.Header.Get("Last-Event-ID"), r.URL.Query().Get("after"), "0"), 10, 64)
	if err != nil {
		return board.ErrNotFound
	}
	events, stop := s.Hub.Subscribe(id, string(v.actor), v.lang)
	defer stop()
	if events == nil {
		return tooManyRequests
	}
	missed, err := s.Store.PostsAfter(r.Context(), id, after, replayBatch)
	if err != nil {
		return err
	}
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Accel-Buffering", "no")

	out := &stream{w: w, rc: http.NewResponseController(w)}
	render := view.RenderPost(s.site.Location, s.site.BaseURL)
	// Without this the server drops the stream when the usual read deadline passes.
	_ = out.rc.SetReadDeadline(time.Time{})
	out.write(": ok\n\n")
	if s.Store.Settings().Rooms {
		out.send(live.ActiveRoomsEvent(s.Rooms.Watched()))
	}
	seen := make(map[int64]bool, len(missed))
	for _, p := range missed {
		seen[p.ID] = true
		out.send(live.Posted(p.ID, render(p, v.lang)))
	}
	// The browser reconnects with the last number it got and takes the next batch.
	if len(missed) == replayBatch {
		return nil
	}
	beat := time.NewTicker(heartbeat)
	defer beat.Stop()
	for out.err == nil {
		select {
		case <-r.Context().Done():
			return nil
		case <-beat.C:
			if !s.liveOn(t.Board) {
				return nil
			}
			out.write(": ping\n\n")
		case e, open := <-events:
			if !open {
				return nil
			}
			// The board may have become private or the session may have ended since the stream opened.
			if !s.stillSees(r, v, t.Board) {
				return nil
			}
			if !seen[e.ID] {
				out.send(e)
			}
		}
	}
	return nil
}

func (s *Server) liveOn(slug string) bool {
	settings := s.Store.Settings()
	if slug == board.RoomsSlug {
		return settings.Rooms
	}
	return settings.Live
}

// stillSees reads the session again only on staff boards, because other boards do not depend on it.
func (s *Server) stillSees(r *http.Request, v *visitor, slug string) bool {
	b, err := s.findBoard(v, slug)
	if err != nil || !b.StaffOnly {
		return err == nil
	}
	v, err = s.identify(r)
	return err == nil && v.staff.CanView(b)
}

func firstSet(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

type stream struct {
	w   http.ResponseWriter
	rc  *http.ResponseController
	err error
}

func (s *stream) send(e live.Event) {
	id := ""
	if e.ID != 0 {
		id = fmt.Sprintf("id: %d\n", e.ID)
	}
	s.write(fmt.Sprintf("event: %s\n%sdata: %s\n\n", e.Name, id, e.Data))
}

func (s *stream) write(text string) {
	if s.err != nil {
		return
	}
	_ = s.rc.SetWriteDeadline(time.Now().Add(writeTimeout))
	if _, s.err = s.w.Write([]byte(text)); s.err == nil {
		s.err = s.rc.Flush()
	}
}

var contentTypes = map[string]string{
	"jpg": "image/jpeg", "png": "image/png", "gif": "image/gif", "webp": "image/webp",
	"mp4": "video/mp4", "webm": "video/webm", "ogg": "audio/ogg", "mp3": "audio/mpeg",
}

type mediaFile struct {
	file   *os.File
	info   os.FileInfo
	name   string
	strong bool
}

func openMediaFile(path, name string, strong bool) (mediaFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return mediaFile{}, err
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return mediaFile{}, err
	}
	return mediaFile{file: f, info: info, name: name, strong: strong}, nil
}

func (s *Server) publicFile(open func(*http.Request) (mediaFile, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m, err := open(r)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				err = board.ErrNotFound
			}
			s.fail(w, r, nil, err)
			return
		}
		defer func() { _ = m.file.Close() }()
		if m.info.IsDir() {
			http.NotFound(w, r)
			return
		}
		_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(mediaTimeout))
		h := w.Header()
		h.Set("Content-Type", contentTypes[m.name[strings.LastIndexByte(m.name, '.')+1:]])
		h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
		if m.strong {
			h.Set("ETag", `"`+m.name+`"`)
		} else {
			h.Set("ETag", fmt.Sprintf(`W/"%x-%x"`, m.info.Size(), m.info.ModTime().UnixNano()))
		}
		http.ServeContent(mediaResponse{w}, r, m.name, m.info.ModTime(), m.file)
	})
}

type mediaResponse struct{ http.ResponseWriter }

func (w mediaResponse) WriteHeader(status int) {
	if status < http.StatusBadRequest {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Header().Set("CDN-Cache-Control", "public, max-age=600")
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w mediaResponse) ReadFrom(src io.Reader) (int64, error) {
	return io.Copy(w.ResponseWriter, src)
}

func (s *Server) mediaFile(r *http.Request) (mediaFile, error) {
	return s.openStored(r.Context(), r.PathValue("name"), s.Library.Source, false)
}

func (s *Server) thumbFile(r *http.Request) (mediaFile, error) {
	return s.openStored(r.Context(), r.PathValue("name"), s.Library.Thumb, true)
}

func (s *Server) openStored(ctx context.Context, name string, locate func(string) (string, error), thumb bool) (mediaFile, error) {
	path, err := locate(name)
	if err != nil {
		return mediaFile{}, err
	}
	m, err := openMediaFile(path, name, !thumb)
	if errors.Is(err, os.ErrNotExist) {
		name, err = s.Store.MediaAlias(ctx, name, thumb)
		if err != nil {
			return mediaFile{}, err
		}
		path, err = locate(name)
		if err != nil {
			return mediaFile{}, err
		}
		return openMediaFile(path, name, !thumb)
	}
	return m, err
}

func (s *Server) stickerFile(r *http.Request) (mediaFile, error) {
	name := r.PathValue("name")
	id, ok := strings.CutSuffix(name, ".webp")
	if !ok {
		return mediaFile{}, board.ErrNotFound
	}
	path, err := s.Library.Sticker(id)
	if err != nil {
		return mediaFile{}, err
	}
	return openMediaFile(path, name, false)
}

func (s *Server) stickersJSON(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	settings := s.Store.Settings()
	if !settings.Stickers || settings.StickerPack == "" {
		writeJSON(w, r, http.StatusOK, []board.Sticker{})
		return nil
	}
	stickers, err := s.Store.Stickers(r.Context(), settings.StickerPack)
	if err != nil {
		return err
	}
	if stickers == nil {
		stickers = []board.Sticker{}
	}
	w.Header().Set("Cache-Control", "public, max-age=60")
	w.Header().Set("CDN-Cache-Control", "public, max-age=60")
	writeJSON(w, r, http.StatusOK, stickers)
	return nil
}

func (s *Server) captchaFile(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if !s.captchas.allow(v.actor) {
		return tooManyRequests
	}
	id, ext, _ := strings.Cut(r.PathValue("file"), ".")
	w.Header().Set("Cache-Control", "no-store")
	var err error
	switch ext {
	case "png":
		w.Header().Set("Content-Type", "image/png")
		err = s.Captcha.WriteImage(w, id)
	case "wav":
		var audio bytes.Buffer
		if err = s.Captcha.WriteAudio(&audio, id); err == nil {
			w.Header().Set("Content-Type", "audio/wav")
			// Safari plays audio only from a server that answers byte ranges.
			http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(audio.Bytes()))
		}
	default:
		return board.ErrNotFound
	}
	if err != nil {
		return board.ErrNotFound
	}
	return nil
}

func (s *Server) health(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.Store.Ping(r.Context()); err != nil {
		return err
	}
	_, err := w.Write([]byte("ok"))
	return err
}
