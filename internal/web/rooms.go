package web

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/a-h/templ"

	"github.com/rawizhere/kpmchan/internal/board"
	"github.com/rawizhere/kpmchan/internal/rooms"
	"github.com/rawizhere/kpmchan/internal/store"
	"github.com/rawizhere/kpmchan/internal/web/view"
)

const (
	defaultRoomTime = 60 * 60
	coverCache      = "private, max-age=3600"
)

func (s *Server) rooms(w http.ResponseWriter, r *http.Request, v *visitor) error {
	b, err := s.findBoard(v, board.RoomsSlug)
	if err != nil {
		return err
	}
	var form *view.RoomForm
	if s.canPost(v, b) && s.Rooms.Ready() {
		if form, err = s.roomForm(r.Context(), v, b, 0); err != nil {
			return err
		}
	}
	archived, err := s.Store.ArchivedRooms(r.Context())
	if err != nil {
		return err
	}
	// The room list in memory can still hold a room that was archived a moment ago.
	open := slices.DeleteFunc(slices.Clone(s.Rooms.All()), func(room board.Room) bool {
		return slices.ContainsFunc(archived, func(a board.Room) bool { return a.ID == room.ID })
	})
	return s.show(w, r, http.StatusOK, view.Rooms(s.roomsFrame(v, b), open, archived, form))
}

func (s *Server) activeRooms(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if _, err := s.findBoard(v, board.RoomsSlug); err != nil {
		return err
	}
	return s.show(w, r, http.StatusOK, view.ActiveRooms(view.Watched(s.Rooms.All())))
}

func (s *Server) roomsFrame(v *visitor, b board.Board) view.Page {
	p := s.boardFrame(v, b)
	p.Title, p.Description = view.TranslateError(v.lang, b.Title), view.TranslateError(v.lang, b.Description)
	return p
}

func (s *Server) roomForm(ctx context.Context, v *visitor, b board.Board, id int64) (*view.RoomForm, error) {
	f, err := s.form(ctx, v, b, id)
	if err != nil {
		return nil, err
	}
	return &view.RoomForm{Form: *f, MaxSeconds: defaultRoomTime}, nil
}

func (s *Server) createRoom(w http.ResponseWriter, r *http.Request, v *visitor) error {
	b, err := s.findBoard(v, board.RoomsSlug)
	if err != nil {
		return err
	}
	return s.postVideo(w, r, v, b, 0)
}

func (s *Server) addVideo(w http.ResponseWriter, r *http.Request, v *visitor) error {
	b, id, err := s.room(r, v)
	if err != nil {
		return err
	}
	return s.postVideo(w, r, v, b, id)
}

func (s *Server) room(r *http.Request, v *visitor) (board.Board, int64, error) {
	b, err := s.findBoard(v, board.RoomsSlug)
	if err != nil {
		return b, 0, err
	}
	id, err := pathID(r, "id")
	return b, id, err
}

func (s *Server) postVideo(w http.ResponseWriter, r *http.Request, v *visitor, b board.Board, id int64) error {
	var notice string
	return s.receive(w, r, v, b, id, sentForm{
		create: func() (board.Post, error) { return s.createVideo(w, r, v, b, id, &notice) },
		path:   func(p board.Post) string { return fmt.Sprintf("/%s/%d", b.Slug, p.ThreadID) },
		notice: func() string { return notice },
		again: func(f view.Form) templ.Component {
			wantPlaylist := id != 0 && checked(r.PostForm, "playlist")
			room := view.RoomForm{
				Form:           f,
				Link:           r.PostFormValue("link"),
				HostOnly:       checked(r.PostForm, "host_only"),
				MaxSeconds:     defaultRoomTime,
				AllowPlaylists: wantPlaylist && s.Store.Settings().RoomPlaylists,
				Playlist:       wantPlaylist,
			}
			if n := number(r.PostForm, "max_seconds"); n > 0 {
				room.MaxSeconds = n
			}
			return view.RoomError(s.roomsFrame(v, b), room)
		},
	})
}

func (s *Server) createVideo(w http.ResponseWriter, r *http.Request, v *visitor, b board.Board, id int64, notice *string) (board.Post, error) {
	link := r.PostFormValue("link")
	wantPlaylist := id != 0 && checked(r.PostForm, "playlist")
	playlistID := ""
	if id != 0 {
		playlistID = youtubePlaylistID(link, !wantPlaylist)
	}
	if wantPlaylist || playlistID != "" {
		return s.importPlaylist(w, r, v, b, id, playlistID, notice)
	}
	videoID := youtubeID(link)
	if videoID == "" {
		return board.Post{}, board.Invalid("Вставьте ссылку на видео YouTube.")
	}
	n := store.NewPost{
		Board: b.Slug, ThreadID: id, Actor: v.actor, Staff: v.staff,
	}
	if id == 0 {
		n.Body = "https://www.youtube.com/watch?v=" + videoID
		var err error
		if n.Subject, n.Room, err = roomOptions(r.PostForm); err != nil {
			return board.Post{}, err
		}
		if err := board.CheckText(true, n.Subject, n.Body, 0); err != nil {
			return board.Post{}, err
		}
	}
	var err error
	if n.Author, n.Tripcode, err = s.author(r); err != nil {
		return board.Post{}, err
	}
	if n.PassOptional, err = s.spendCaptcha(w, r, v, b, id == 0, n.Body); err != nil {
		return board.Post{}, err
	}
	s.ensurePoster(w, v)
	n.Poster = v.poster
	if !s.lookups.allow(v.actor) {
		return board.Post{}, tooManyRequests
	}
	video, err := s.Rooms.Video(r.Context(), videoID)
	if err != nil {
		return board.Post{}, err
	}
	n.Video = &video
	if id != 0 {
		if err := s.Store.AddVideo(r.Context(), n); err != nil {
			return board.Post{}, err
		}
		s.Hub.RoomChanged(id)
		return board.Post{ThreadID: id}, nil
	}
	return s.Posting.Create(r.Context(), n, nil)
}

func (s *Server) importPlaylist(w http.ResponseWriter, r *http.Request, v *visitor, b board.Board, id int64, playlistID string, notice *string) (board.Post, error) {
	if !s.Store.Settings().RoomPlaylists {
		return board.Post{}, board.Invalid("Загрузка плейлистов выключена.")
	}
	if playlistID == "" {
		return board.Post{}, board.Invalid("Вставьте ссылку на плейлист YouTube.")
	}
	room, err := s.Rooms.View(r.Context(), id, v.inRoom())
	if err != nil {
		return board.Post{}, err
	}
	if !room.IsHost {
		return board.Post{}, board.Invalid("Загружать плейлисты может только ведущий комнаты.")
	}
	n := store.NewPost{
		Board: b.Slug, ThreadID: id, Actor: v.actor, Staff: v.staff,
	}
	if n.Author, n.Tripcode, err = s.author(r); err != nil {
		return board.Post{}, err
	}
	if n.PassOptional, err = s.spendCaptcha(w, r, v, b, false, ""); err != nil {
		return board.Post{}, err
	}
	s.ensurePoster(w, v)
	n.Poster = v.poster
	if !s.lookups.allow(v.actor) {
		return board.Post{}, tooManyRequests
	}
	videos, err := s.Rooms.Playlist(r.Context(), playlistID)
	if err != nil {
		return board.Post{}, err
	}
	added, err := s.Store.AddPlaylist(r.Context(), n, videos)
	if err != nil {
		return board.Post{}, err
	}
	if v.lang == "en" {
		*notice = fmt.Sprintf("Added %d of %d videos.", added, len(videos))
	} else {
		*notice = fmt.Sprintf("Добавлено видео: %d из %d.", added, len(videos))
	}
	s.Hub.RoomChanged(id)
	return board.Post{ThreadID: id}, nil
}

var playlistIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{10,64}$`)

func youtubePlaylistID(link string, strict bool) string {
	link = board.NormalizeLine(link)
	if link == "" {
		return ""
	}
	if !strings.Contains(link, "://") {
		link = "https://" + link
	}
	u, err := url.Parse(link)
	if err != nil || u.User != nil || u.Port() != "" || (u.Scheme != "https" && u.Scheme != "http") {
		return ""
	}
	switch strings.ToLower(u.Hostname()) {
	case "youtube.com", "www.youtube.com", "m.youtube.com", "music.youtube.com", "www.youtube-nocookie.com", "youtu.be":
	default:
		return ""
	}
	if strict && u.Path != "/playlist" {
		return ""
	}
	id := u.Query().Get("list")
	if !playlistIDPattern.MatchString(id) {
		return ""
	}
	return id
}

func youtubeID(link string) string {
	link = board.NormalizeLine(link)
	if !strings.Contains(link, "://") {
		link = "https://" + link
	}
	if p := board.MediaPreview(link); p.Kind == "youtube" {
		return p.ID
	}
	return ""
}

func (v *visitor) inRoom() store.RoomActor {
	return store.RoomActor{Actor: v.actor, Poster: v.poster, Staff: v.staff}
}

func (s *Server) showRoom(w http.ResponseWriter, r *http.Request, v *visitor, p view.Page, t board.Thread, posts templ.Component, form *view.Form, size int) error {
	room, err := s.Rooms.View(r.Context(), t.ID, v.inRoom())
	if err != nil {
		return err
	}
	name := room.Name
	if room.Shared {
		name, p.Description = view.TranslateError(v.lang, name), view.TranslateError(v.lang, p.Description)
	}
	p.Title = name + " · " + view.TranslateError(v.lang, board.RoomsBoard.Title)
	var add *view.RoomForm
	if form != nil {
		if s.Rooms.Ready() && (!room.HostOnly || room.Manages) {
			add = &view.RoomForm{
				Form:           *form,
				AllowPlaylists: room.IsHost && s.Store.Settings().RoomPlaylists,
			}
		}
	}
	pager := view.Pager{Total: t.Pages(size)}
	return s.show(w, r, http.StatusOK, view.Room(p, room, t, pager, posts, form, add))
}

func (s *Server) roomPanel(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if _, err := s.findBoard(v, board.RoomsSlug); err != nil {
		return err
	}
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	room, err := s.Rooms.View(r.Context(), id, v.inRoom())
	if err != nil {
		return err
	}
	w.Header().Set("Cache-Control", "private, no-store")
	return s.show(w, r, http.StatusOK, view.RoomPanel(room))
}

func (s *Server) clearQueue(w http.ResponseWriter, r *http.Request, v *visitor) error {
	return s.roomAction(w, r, v, func(id int64) error {
		if err := s.Store.ClearQueue(r.Context(), id, v.inRoom()); err != nil {
			return err
		}
		s.Hub.RoomChanged(id)
		return nil
	})
}

func (s *Server) upVideo(w http.ResponseWriter, r *http.Request, v *visitor) error {
	return s.roomAction(w, r, v, func(id int64) error {
		video, err := pathID(r, "video")
		if err != nil {
			return err
		}
		return s.Store.UpVideo(r.Context(), id, video, v.inRoom())
	})
}

func (s *Server) moveVideo(w http.ResponseWriter, r *http.Request, v *visitor) error {
	return s.roomAction(w, r, v, func(id int64) error {
		video, err := pathID(r, "video")
		if err != nil {
			return err
		}
		if err := s.Store.MoveVideo(r.Context(), id, video, v.inRoom(), r.PostFormValue("dir")); err != nil {
			return err
		}
		s.Hub.RoomChanged(id)
		return nil
	})
}

func (s *Server) skipVideo(w http.ResponseWriter, r *http.Request, v *visitor) error {
	return s.roomAction(w, r, v, func(id int64) error {
		video, err := pathID(r, "video")
		if err != nil {
			return err
		}
		return s.Rooms.Skip(r.Context(), id, video, v.inRoom())
	})
}

func (s *Server) controlRoom(w http.ResponseWriter, r *http.Request, v *visitor) error {
	return s.roomAction(w, r, v, func(id int64) error {
		return s.Store.ControlRoom(r.Context(), id, v.inRoom(), r.PostFormValue("control"), number(r.PostForm, "seconds"))
	})
}

func (s *Server) updateRoom(w http.ResponseWriter, r *http.Request, v *visitor) error {
	return s.roomAction(w, r, v, func(id int64) error {
		if err := r.ParseForm(); err != nil {
			return err
		}
		name, room, err := roomOptions(r.PostForm)
		if err != nil {
			return err
		}
		if name == "" {
			return board.Invalid("Напишите название комнаты.")
		}
		if utf8.RuneCountInString(name) > board.MaxSubject {
			return board.Invalid("Название длиннее 100 символов.")
		}
		if err := s.Store.UpdateRoom(r.Context(), id, v.inRoom(), name, *room); err != nil {
			return err
		}
		s.Hub.RoomChanged(id)
		return nil
	})
}

func roomOptions(f url.Values) (string, *store.NewRoom, error) {
	room := &store.NewRoom{HostOnly: checked(f, "host_only"), MaxSeconds: number(f, "max_seconds")}
	if !slices.Contains(board.RoomLengths, room.MaxSeconds) {
		return "", nil, board.Invalid("Выберите длину видео из списка.")
	}
	return board.NormalizeLine(f.Get("subject")), room, nil
}

func (s *Server) archiveRoom(w http.ResponseWriter, r *http.Request, v *visitor) error {
	return s.roomAction(w, r, v, func(id int64) error {
		if err := s.Store.ArchiveRoom(r.Context(), id, v.inRoom()); err != nil {
			return err
		}
		s.Hub.RoomChanged(id)
		return nil
	})
}

func (s *Server) roomAction(w http.ResponseWriter, r *http.Request, v *visitor, act func(id int64) error) error {
	b, id, err := s.room(r, v)
	if err != nil {
		return err
	}
	if err := s.Store.CheckBan(r.Context(), v.actor, b.Slug); err != nil {
		return err
	}
	if err := act(id); err != nil {
		return err
	}
	if wantsJSON(r) {
		writeJSON(w, r, http.StatusOK, map[string]bool{"ok": true})
		return nil
	}
	return seeOther(w, r, fmt.Sprintf("/%s/%d", b.Slug, id))
}

func (s *Server) searchYouTube(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if _, err := s.findBoard(v, board.RoomsSlug); err != nil {
		return err
	}
	if !s.Rooms.Ready() {
		return rooms.ErrYouTubeDown
	}
	if !s.lookups.allow(v.actor) {
		return tooManyRequests
	}
	found, err := s.Rooms.Search(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		return err
	}
	type item struct {
		ID      string `json:"id"`
		Title   string `json:"title"`
		Channel string `json:"channel,omitempty"`
		Seconds int    `json:"seconds,omitempty"`
		Cover   string `json:"cover"`
	}
	items := make([]item, len(found))
	for i, video := range found {
		items[i] = item{
			ID:      video.Video,
			Title:   video.Title,
			Channel: video.Channel,
			Seconds: video.Seconds,
			Cover:   "/posts/player/youtube/" + video.Video + "/cover",
		}
	}
	w.Header().Set("Cache-Control", "private, max-age=300")
	writeJSON(w, r, http.StatusOK, map[string][]item{"items": items})
	return nil
}

func (s *Server) cover(w http.ResponseWriter, r *http.Request, v *visitor) error {
	id := r.PathValue("mediaID")
	if !s.Store.Settings().Rooms || !board.ValidPlayerID("youtube", id) {
		return board.ErrNotFound
	}
	info, cached := s.players.find("youtube", id)
	if !cached {
		if !s.covers.allow(v.actor) {
			return tooManyRequests
		}
		info = s.players.load(r.Context(), "youtube", id)
	}
	if info == nil || len(info.Cover) == 0 {
		return board.ErrNotFound
	}
	w.Header().Set("Cache-Control", coverCache)
	w.Header().Set("Content-Type", "image/jpeg")
	_, err := w.Write(info.Cover)
	return err
}
