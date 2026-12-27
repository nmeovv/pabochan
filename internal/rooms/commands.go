package rooms

import (
	"context"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/rawizhere/pabochan/internal/board"
	"github.com/rawizhere/pabochan/internal/posting"
	"github.com/rawizhere/pabochan/internal/store"
)

func (s *Service) changeAndNotify(id int64, write func() error) error {
	if err := write(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.changed[id] = true
	return nil
}

type SubmitResult struct {
	board.Link
	Added, Total int
}

// Submission defers the YouTube lookup and write until the form passes admission.
type Submission func() (SubmitResult, error)

func (s *Service) Prepare(ctx context.Context, posts *posting.Service, n *store.NewPost, by store.RoomActor, link string, wantPlaylist bool) (Submission, error) {
	playlist := PlaylistID(link, !wantPlaylist)
	var body string
	var load func() error
	if wantPlaylist || playlist != "" {
		if !s.store.Settings().RoomPlaylists {
			return nil, board.Invalid("Playlist import is disabled.")
		}
		if playlist == "" {
			return nil, board.Invalid("Paste a link to a YouTube playlist.")
		}
		body = "https://www.youtube.com/playlist?list=" + playlist
		load = func() error {
			videos, err := s.lookup.Playlist(ctx, playlist)
			n.Videos = videos
			return err
		}
	} else {
		videoID := VideoID(link)
		if videoID == "" {
			return nil, board.Invalid("Paste a link to a YouTube video.")
		}
		body = "https://www.youtube.com/watch?v=" + videoID
		load = func() error {
			video, err := s.lookup.Video(ctx, videoID)
			n.Video = &video
			return err
		}
	}
	if !s.Ready() {
		return nil, ErrYouTubeDown
	}
	if n.ThreadID == 0 {
		if n.Room == nil {
			return nil, board.ErrNotFound
		}
		n.Body = body
		if err := CheckOptions(*n.Room); err != nil {
			return nil, err
		}
		if err := posts.Check(ctx, *n, nil); err != nil {
			return nil, err
		}
		return func() (SubmitResult, error) {
			if err := load(); err != nil {
				return SubmitResult{}, err
			}
			link, err := posts.Create(ctx, *n, nil)
			return SubmitResult{Link: link}, err
		}, nil
	}
	if playlist != "" {
		room, err := s.View(ctx, n.ThreadID, by, 0)
		if err != nil {
			return nil, err
		}
		if !room.IsHost {
			return nil, board.Invalid("Only the room host can load playlists.")
		}
	}
	return func() (SubmitResult, error) {
		if err := load(); err != nil {
			return SubmitResult{}, err
		}
		return s.enqueue(ctx, *n)
	}, nil
}

func (s *Service) enqueue(ctx context.Context, n store.NewPost) (SubmitResult, error) {
	result := SubmitResult{Link: board.Link{ThreadID: n.ThreadID}}
	err := s.changeAndNotify(n.ThreadID, func() error {
		if n.Video != nil {
			return s.store.AddVideo(ctx, n)
		}
		result.Total = len(n.Videos)
		var err error
		result.Added, err = s.store.AddPlaylist(ctx, n, n.Videos)
		return err
	})
	return result, err
}

func (s *Service) ClearQueue(ctx context.Context, id int64, by store.RoomActor) error {
	return s.changeAndNotify(id, func() error { return s.store.ClearQueue(ctx, id, by) })
}

func (s *Service) ShuffleOwnVideos(ctx context.Context, id int64, by store.RoomActor) error {
	return s.changeAndNotify(id, func() error { return s.store.ShuffleOwnVideos(ctx, id, by) })
}

func (s *Service) Up(ctx context.Context, id, video int64, by store.RoomActor) error {
	return s.changeAndNotify(id, func() error { return s.store.UpVideo(ctx, id, video, by) })
}

func (s *Service) Move(ctx context.Context, id, video int64, by store.RoomActor, dir string, own bool) error {
	return s.changeAndNotify(id, func() error { return s.store.MoveVideo(ctx, id, video, by, dir, own) })
}

func (s *Service) Skip(ctx context.Context, id, video int64, by store.RoomActor) error {
	return s.changeAndNotify(id, func() error { return s.store.SkipVideo(ctx, id, video, by, s.audience(id, by)) })
}

func (s *Service) Control(ctx context.Context, id int64, by store.RoomActor, action string, seconds int) error {
	return s.changeAndNotify(id, func() error { return s.store.ControlRoom(ctx, id, by, action, seconds) })
}

func (s *Service) Update(ctx context.Context, id int64, by store.RoomActor, name string, options store.NewRoom) error {
	if err := CheckOptions(options); err != nil {
		return err
	}
	if name == "" {
		return board.Invalid("Enter a room name.")
	}
	if utf8.RuneCountInString(name) > board.MaxSubject {
		return board.Invalid("The name is longer than 100 characters.")
	}
	return s.changeAndNotify(id, func() error { return s.store.UpdateRoom(ctx, id, by, name, options) })
}

func (s *Service) Archive(ctx context.Context, id int64, by store.RoomActor) error {
	return s.changeAndNotify(id, func() error { return s.store.ArchiveRoom(ctx, id, by) })
}

func CheckOptions(options store.NewRoom) error {
	if !slices.Contains(board.RoomLengths, options.MaxSeconds) {
		return board.Invalid("Pick a video length from the list.")
	}
	if !slices.Contains(board.RoomRepeats, options.RepeatSeconds) {
		return board.Invalid("Choose how often a video may repeat from the list.")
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
