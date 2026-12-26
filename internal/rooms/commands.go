package rooms

import (
	"context"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/rawizhere/pabochan/internal/board"
	"github.com/rawizhere/pabochan/internal/store"
)

// change runs a write to a room. The next tick tells its viewers, once for all writes, because every reload counts against their request limit.
func (s *Service) change(id int64, write func() error) error {
	if err := write(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.changed[id] = true
	return nil
}

// AddVideo looks a video up and puts it into the queue of the room n.ThreadID.
func (s *Service) AddVideo(ctx context.Context, n store.NewPost, videoID string) error {
	video, err := s.Video(ctx, videoID)
	if err != nil {
		return err
	}
	n.Video = &video
	return s.change(n.ThreadID, func() error { return s.store.AddVideo(ctx, n) })
}

// AddPlaylist returns how many videos of the playlist were added and how many it has.
func (s *Service) AddPlaylist(ctx context.Context, n store.NewPost, playlistID string) (added, total int, err error) {
	if s.lookup == nil {
		return 0, 0, ErrYouTubeDown
	}
	videos, err := s.lookup.Playlist(ctx, playlistID)
	if err != nil {
		return 0, 0, err
	}
	err = s.change(n.ThreadID, func() (err error) {
		added, err = s.store.AddPlaylist(ctx, n, videos)
		return err
	})
	return added, len(videos), err
}

func (s *Service) ClearQueue(ctx context.Context, id int64, by store.RoomActor) error {
	return s.change(id, func() error { return s.store.ClearQueue(ctx, id, by) })
}

func (s *Service) ShuffleQueue(ctx context.Context, id int64, by store.RoomActor) error {
	return s.change(id, func() error { return s.store.ShuffleQueue(ctx, id, by) })
}

func (s *Service) Up(ctx context.Context, id, video int64, by store.RoomActor) error {
	return s.change(id, func() error { return s.store.UpVideo(ctx, id, video, by) })
}

func (s *Service) Move(ctx context.Context, id, video int64, by store.RoomActor, dir string, own bool) error {
	return s.change(id, func() error { return s.store.MoveVideo(ctx, id, video, by, dir, own) })
}

func (s *Service) Skip(ctx context.Context, id, video int64, by store.RoomActor) error {
	return s.change(id, func() error { return s.store.SkipVideo(ctx, id, video, by, s.audience(id, by)) })
}

func (s *Service) Control(ctx context.Context, id int64, by store.RoomActor, action string, seconds int) error {
	return s.change(id, func() error { return s.store.ControlRoom(ctx, id, by, action, seconds) })
}

func (s *Service) Update(ctx context.Context, id int64, by store.RoomActor, name string, options store.NewRoom) error {
	if err := CheckOptions(options); err != nil {
		return err
	}
	if name == "" {
		return board.Invalid("Напишите название комнаты.")
	}
	if utf8.RuneCountInString(name) > board.MaxSubject {
		return board.Invalid("Название длиннее 100 символов.")
	}
	return s.change(id, func() error { return s.store.UpdateRoom(ctx, id, by, name, options) })
}

func (s *Service) Archive(ctx context.Context, id int64, by store.RoomActor) error {
	return s.change(id, func() error { return s.store.ArchiveRoom(ctx, id, by) })
}

func CheckOptions(options store.NewRoom) error {
	if !slices.Contains(board.RoomLengths, options.MaxSeconds) {
		return board.Invalid("Выберите длину видео из списка.")
	}
	if !slices.Contains(board.RoomRepeats, options.RepeatSeconds) {
		return board.Invalid("Выберите повтор видео из списка.")
	}
	return nil
}

var playlistIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{10,64}$`)

// PlaylistID returns "" for a link without a playlist. With strict, a video that plays inside a playlist does not count.
func PlaylistID(link string, strict bool) string {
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

// VideoID returns "" for a link that is not a YouTube video.
func VideoID(link string) string {
	link = board.NormalizeLine(link)
	if !strings.Contains(link, "://") {
		link = "https://" + link
	}
	if p := board.MediaPreview(link); p.Kind == "youtube" {
		return p.ID
	}
	return ""
}
