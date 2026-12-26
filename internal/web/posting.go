package web

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"

	"github.com/rawizhere/kpmchan/internal/board"
	"github.com/rawizhere/kpmchan/internal/identity"
	"github.com/rawizhere/kpmchan/internal/media"
	"github.com/rawizhere/kpmchan/internal/posting"
	"github.com/rawizhere/kpmchan/internal/store"
	"github.com/rawizhere/kpmchan/internal/web/view"
)

const (
	uploadLimit   = 95 << 20
	uploadTimeout = 5 * time.Minute
	// Ten files at five minutes of ffmpeg each, plus the wait for a free slot.
	processTimeout = time.Hour
	formMemory     = 1 << 20
	wrongCaptcha   = board.Invalid("Капча введена неверно.")
)

// submit creates a thread or a reply.
func (s *Server) submit(w http.ResponseWriter, r *http.Request, v *visitor) error {
	b, err := s.findBoard(v, r.PathValue("board"))
	if err != nil {
		return err
	}
	var threadID int64
	if r.PathValue("thread") != "" {
		if threadID, err = pathID(r, "thread"); err != nil {
			return err
		}
	}
	return s.receive(w, r, v, b, threadID, sentForm{
		create: func() (board.Post, error) { return s.create(w, r, v, b, threadID) },
		path:   func(p board.Post) string { return fmt.Sprintf("/%s/%d#p%d", b.Slug, p.ThreadID, p.ID) },
		again: func(f view.Form) templ.Component {
			f.Icon, f.Sticker = r.PostFormValue("icon"), r.PostFormValue("sticker")
			f.Body, f.Sage = r.PostFormValue("body"), checked(r.PostForm, "sage")
			f.VideoURL = strings.TrimSpace(r.PostFormValue("video_url"))
			f.VideoRotate, _ = strconv.Atoi(r.PostFormValue("video_rotate"))
			return view.PostError(s.boardFrame(v, b), f)
		},
	})
}

// sentForm describes a post or video submission.
type sentForm struct {
	create func() (board.Post, error)
	path   func(board.Post) string
	again  func(view.Form) templ.Component
	notice func() string
}

// Scripts get JSON, plain forms get a redirect.
func (s *Server) receive(w http.ResponseWriter, r *http.Request, v *visitor, b board.Board, threadID int64, sent sentForm) error {
	if err := s.Store.CheckBan(r.Context(), v.actor, b.Slug); err != nil {
		return err
	}
	if err := readUpload(w, r); err != nil {
		return err
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()

	if r.PostFormValue("website") != "" && !s.Store.Settings().Adaptive() {
		return s.reject(w, r, v, b, threadID, sent, board.Invalid("Не удалось отправить пост."))
	}
	post, err := sent.create()
	if err != nil {
		s.risk.forget(v.attempt)
		return s.reject(w, r, v, b, threadID, sent, err)
	}
	path := sent.path(post)
	if wantsJSON(r) {
		answer := map[string]any{"url": path}
		if post.ID != 0 {
			answer["id"] = post.ID
		}
		if sent.notice != nil {
			if msg := sent.notice(); msg != "" {
				answer["notice"] = msg
			}
		}
		writeJSON(w, r, http.StatusCreated, answer)
		return nil
	}
	return seeOther(w, r, path)
}

// keepOpen replaces the deadlines of ordinary requests. A passed read deadline also cancels the request context.
func keepOpen(w http.ResponseWriter, d time.Duration) error {
	rc := http.NewResponseController(w)
	deadline := time.Now().Add(d)
	return errors.Join(rc.SetReadDeadline(deadline), rc.SetWriteDeadline(deadline))
}

// readUpload gives slow connections and media processing more time than ordinary requests get.
func readUpload(w http.ResponseWriter, r *http.Request) error {
	if err := keepOpen(w, uploadTimeout); err != nil {
		return err
	}
	err := r.ParseMultipartForm(formMemory)
	if err == nil {
		return keepOpen(w, processTimeout)
	}
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		return err
	}
	return board.Invalid("Форма не читается. Обновите страницу.")
}

func (s *Server) create(w http.ResponseWriter, r *http.Request, v *visitor, b board.Board, threadID int64) (board.Post, error) {
	files := r.MultipartForm.File["files"]
	form := r.MultipartForm.Value
	newThread := threadID == 0
	settings := s.Store.Settings()
	if !newThread && settings.ReplyLimit && v.staff.RoleOn(b.Slug) < board.Janitor && !s.replies.allow(v.actor) {
		return board.Post{}, board.TooFast{}
	}
	var stickerID string
	if settings.Stickers {
		stickerID = r.PostFormValue("sticker")
	}
	videoURL := strings.TrimSpace(r.PostFormValue("video_url"))
	videoRotate := 0
	if videoURL != "" {
		if !settings.URLUploads {
			return board.Post{}, board.Invalid("Загрузка видео по ссылке выключена.")
		}
		if !settings.Uploads {
			return board.Post{}, board.Invalid("Загрузка файлов выключена.")
		}
		if !settings.AudioVideo {
			return board.Post{}, board.Invalid("Видео и аудио выключены, можно приложить только картинки.")
		}
		if rawRot := strings.TrimSpace(r.PostFormValue("video_rotate")); rawRot != "" {
			var err error
			videoRotate, err = strconv.Atoi(rawRot)
			if err != nil || !media.ValidRotation(videoRotate) {
				return board.Post{}, board.Invalid("Поворот видео: 0, 90, 180 или 270 градусов.")
			}
		}
		if _, _, _, err := media.ParseVideoURL(videoURL); err != nil {
			return board.Post{}, err
		}
	}
	mediaCount := len(files)
	if stickerID != "" {
		mediaCount++
	}
	if videoURL != "" {
		mediaCount++
	}
	if len(files)+b2i(videoURL != "") > b.MaxFiles && (len(files) > 0 || videoURL != "") {
		return board.Post{}, board.Invalid(fmt.Sprintf("Файлов в посте может быть не больше %d.", b.MaxFiles))
	}
	if err := board.CheckText(newThread, board.NormalizeLine(r.PostFormValue("subject")), board.NormalizeBody(r.PostFormValue("body")), mediaCount); err != nil {
		return board.Post{}, err
	}
	if settings.Polls {
		if _, _, err := board.ParsePoll(board.NormalizeBody(r.PostFormValue("body"))); err != nil {
			return board.Post{}, err
		}
	}
	author, tripcode, err := s.author(r)
	if err != nil {
		return board.Post{}, err
	}
	var icon string
	if settings.Icons {
		icon = r.PostFormValue("icon")
		if err := board.CheckIcon(icon); err != nil {
			return board.Post{}, err
		}
	}
	passOptional, err := s.spendCaptcha(w, r, v, b, newThread, r.PostFormValue("body"))
	if err != nil {
		return board.Post{}, err
	}
	uploads := make([]posting.Upload, len(files))
	for i, f := range files {
		uploads[i] = posting.Upload{Name: f.Filename, Spoiler: len(form["spoiler"]) > 0, Open: opener(f)}
	}
	if videoURL != "" {
		dl, err := s.Library.DownloadVideo(r.Context(), videoURL, settings.MaxFileMB)
		if err != nil {
			return board.Post{}, err
		}
		defer func() { _ = dl.Close() }()
		uploads = append(uploads, posting.Upload{
			Name:    dl.Name,
			Spoiler: len(form["spoiler"]) > 0,
			Rotate:  videoRotate,
			Open:    dl.Open,
		})
	}
	return s.Posting.Create(r.Context(), store.NewPost{
		Board: b.Slug, ThreadID: threadID,
		Subject: r.PostFormValue("subject"), Body: r.PostFormValue("body"),
		Sage: checked(r.PostForm, "sage"), Capcode: checked(r.PostForm, "capcode"),
		Author: author, Tripcode: tripcode, Icon: icon, StickerID: stickerID,
		Actor: v.actor, Poster: v.poster, Staff: v.staff, PassOptional: passOptional,
	}, uploads)
}

func (s *Server) author(r *http.Request) (name, tripcode string, err error) {
	if !s.Store.Settings().Names {
		return "", "", nil
	}
	name, password, err := board.SplitName(r.PostFormValue("name"))
	if err != nil {
		return "", "", err
	}
	return name, s.hasher.Tripcode(password), nil
}

func opener(f *multipart.FileHeader) func() (io.ReadCloser, error) {
	return func() (io.ReadCloser, error) { return f.Open() }
}

func (s *Server) ensurePoster(w http.ResponseWriter, v *visitor) {
	if v.poster == nil {
		token := identity.NewToken()
		v.poster = identity.TokenHash(token)
		s.setCookie(w, posterCookie, token, posterLifetime)
	}
}

func (s *Server) react(w http.ResponseWriter, r *http.Request, v *visitor) error {
	ctx := r.Context()
	p, err := s.visiblePost(r, v)
	if err != nil {
		return err
	}
	b, err := s.findBoard(v, p.Board)
	if err != nil {
		return err
	}
	if !s.canPost(v, b) {
		return board.ErrForbidden
	}
	if err = s.Store.CheckBan(ctx, v.actor, p.Board); err != nil {
		return err
	}
	s.ensurePoster(w, v)
	p, err = s.Posting.React(ctx, p.ID, v.poster, r.PostFormValue("emoji"))
	if err != nil {
		return err
	}
	if wantsJSON(r) {
		writeJSON(w, r, http.StatusOK, p.Reactions)
		return nil
	}
	return seeOther(w, r, board.Link{Board: p.Board, ThreadID: p.ThreadID, PostID: p.ID}.Path())
}

func (s *Server) votePoll(w http.ResponseWriter, r *http.Request, v *visitor) error {
	ctx := r.Context()
	p, err := s.visiblePost(r, v)
	if err != nil {
		return err
	}
	b, err := s.findBoard(v, p.Board)
	if err != nil {
		return err
	}
	if !s.canPost(v, b) {
		return board.ErrForbidden
	}
	if err = s.Store.CheckBan(ctx, v.actor, p.Board); err != nil {
		return err
	}
	optionID, err := strconv.ParseInt(r.PostFormValue("option"), 10, 64)
	if err != nil || optionID <= 0 {
		return board.Invalid("Выберите вариант ответа.")
	}
	p, err = s.Posting.VotePoll(ctx, p.ID, optionID, v.actor)
	if err != nil {
		return err
	}
	if wantsJSON(r) {
		writeJSON(w, r, http.StatusOK, p.Poll)
		return nil
	}
	return seeOther(w, r, board.Link{Board: p.Board, ThreadID: p.ThreadID, PostID: p.ID}.Path())
}

func b2i(v bool) int {
	if v {
		return 1
	}
	return 0
}

// spendCaptcha checks the answer before any file is processed. A post with an optional pass costs credits only if there are any.
func (s *Server) spendCaptcha(w http.ResponseWriter, r *http.Request, v *visitor, b board.Board, newThread bool, body string) (passOptional bool, err error) {
	if v.staff.RoleOn(b.Slug) >= board.Janitor {
		return false, nil
	}
	newcomer := v.poster == nil
	s.ensurePoster(w, v)
	settings := s.Store.Settings()
	if !settings.Captcha {
		return false, nil
	}
	a := &attempt{
		actor: string(v.actor), subnet: string(v.subnet), poster: string(v.poster),
		text: textKey(s.hasher, body), thread: newThread, newcomer: newcomer,
	}
	if answer := r.PostFormValue("captcha"); answer != "" {
		if !s.Captcha.Verify(r.PostFormValue("captcha_id"), answer) {
			return false, wrongCaptcha
		}
		if err := s.Store.GrantPass(r.Context(), v.poster); err != nil {
			return false, err
		}
		if settings.Adaptive() {
			a.pass, v.attempt = true, a
			s.risk.solved(a)
		}
		return false, nil
	}
	if a.pass, err = s.Store.HasPass(r.Context(), v.poster, newThread); err != nil {
		return false, err
	}
	if !settings.Adaptive() {
		if !a.pass {
			return false, board.ErrCaptchaNeeded
		}
		return false, nil
	}
	reasons, score := formRisk(r, s.hasher, a)
	if !s.risk.admit(a, reasons, score) {
		return false, board.ErrCaptchaNeeded
	}
	v.attempt = a
	return !a.pass, nil
}

// reject returns the form with the typed text and a fresh captcha when it is needed.
func (s *Server) reject(w http.ResponseWriter, r *http.Request, v *visitor, b board.Board, threadID int64, sent sentForm, cause error) error {
	status, text := explain(r.Context(), cause)
	if status == http.StatusInternalServerError || errors.Is(cause, context.Canceled) {
		return cause
	}
	text = view.TranslateError(v.lang, text)
	f, err := s.form(r.Context(), v, b, threadID)
	if err != nil {
		return err
	}
	// A second try right after an error is not a bot in a hurry.
	if _, ok := freshStamp(s.hasher, r.PostFormValue("form_ts")); ok {
		f.Stamp = r.PostFormValue("form_ts")
	}
	if wantsJSON(r) {
		// An empty captcha tells the page to hide the solved one. Errors from other places leave it alone.
		writeJSON(w, r, status, map[string]string{"error": text, "captcha": f.CaptchaID, "form_ts": f.Stamp})
		return nil
	}
	f.Error, f.Name, f.Subject = text, r.PostFormValue("name"), r.PostFormValue("subject")
	return s.show(w, r, status, sent.again(*f))
}

func (s *Server) report(w http.ResponseWriter, r *http.Request, v *visitor) error {
	p, err := s.visiblePost(r, v)
	if err != nil {
		return err
	}
	if err := s.Store.CheckBan(r.Context(), v.actor, p.Board); err != nil {
		return err
	}
	if err := s.Store.Report(r.Context(), p.ID, v.actor, board.NormalizeLine(r.PostFormValue("reason"))); err != nil {
		return err
	}
	if wantsJSON(r) {
		writeJSON(w, r, http.StatusOK, map[string]string{"message": view.TranslateError(v.lang, "Жалоба отправлена")})
		return nil
	}
	return s.show(w, r, http.StatusOK, view.Message(s.page(v, view.TranslateError(v.lang, "Жалоба")), "Жалоба отправлена", "Модераторы её посмотрят."))
}

func (s *Server) deleteOwn(w http.ResponseWriter, r *http.Request, v *visitor) error {
	p, err := s.visiblePost(r, v)
	if err != nil {
		return err
	}
	removed, err := s.Posting.DeleteOwn(r.Context(), p.ID, v.poster)
	if err != nil {
		return err
	}
	if wantsJSON(r) {
		writeJSON(w, r, http.StatusOK, map[string]any{"deleted": p.ID, "url": afterRemoval(p, removed)})
		return nil
	}
	return seeOther(w, r, afterRemoval(p, removed))
}

// afterRemoval leads back to the thread, or to the board when the thread is gone.
func afterRemoval(p board.Post, removed []store.Removed) string {
	for _, gone := range removed {
		if gone.PostID == p.ThreadID {
			return "/" + p.Board + "/"
		}
	}
	return fmt.Sprintf("/%s/%d", p.Board, p.ThreadID)
}
