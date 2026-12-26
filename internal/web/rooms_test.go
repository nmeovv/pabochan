package web_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/rawizhere/kpmchan/internal/board"
	"github.com/rawizhere/kpmchan/internal/store/storetest"
)

type videos struct{}

func (videos) Video(_ context.Context, id string) (board.Video, error) {
	return board.Video{Video: id, Title: "Video " + id, Seconds: 200}, nil
}

func (videos) Search(_ context.Context, query string) ([]board.Video, error) {
	return []board.Video{{Video: "aaaaaaaaaaa", Title: "Found " + query, Channel: "KPopTV", Seconds: 195}}, nil
}

func (videos) Playlist(_ context.Context, _ string) ([]board.Video, error) {
	return []board.Video{
		{Video: "pppppppppp1", Title: "Playlist 1", Seconds: 180},
		{Video: "pppppppppp2", Title: "Playlist 2", Seconds: 210},
		{Video: "pppppppppp3", Title: "Playlist 3", Seconds: 150},
		{Video: "pppppppppp4", Title: "Playlist 4", Seconds: 240},
	}, nil
}

func roomSite(t *testing.T) site {
	settings := storetest.Relaxed()
	settings.Rooms = true
	settings.RoomPlaylists = true
	return newSite(t, settings)
}

func TestRoomsAreHiddenUntilTurnedOn(t *testing.T) {
	b := newSite(t, storetest.Relaxed()).browser()
	for _, path := range []string{"/rooms/", "/rooms/search?q=kpop", "/rooms/1", "/rooms/1/panel", "/rooms/catalog", "/posts/player/youtube/aaaaaaaaaaa/cover"} {
		if p := b.get(path); p.status != http.StatusNotFound {
			t.Errorf("%s: %d", path, p.status)
		}
	}
	if status, _ := b.post("/rooms/", nil, "subject", "s", "link", "https://youtu.be/aaaaaaaaaaa", "max_seconds", "600"); status != http.StatusNotFound {
		t.Errorf("open a room: %d", status)
	}
	if strings.Contains(b.get("/").body, "/rooms/") {
		t.Error("the home page links to the rooms")
	}
}

func TestRoomPasswordCannotBeGuessed(t *testing.T) {
	s := roomSite(t)
	status, a := s.browser().post("/rooms/", nil, "subject", "s", "link", "https://youtu.be/aaaaaaaaaaa", "max_seconds", "600", "name", "Mina#secret")
	if status != http.StatusCreated {
		t.Fatalf("open a room: %d %+v", status, a)
	}
	claim := fmt.Sprintf("/rooms/%d/claim", a.ID)
	thief := s.browser()
	for range 10 {
		thief.form(claim, "password", "wrong")
	}
	if p := thief.form(claim, "password", "secret"); p.status != http.StatusTooManyRequests {
		t.Errorf("guessing is not limited: %d", p.status)
	}
}

func TestRoomPlaylistHostOnlyEndpoint(t *testing.T) {
	s := roomSite(t)
	host, guest := s.browser(), s.browser()
	status, a := host.post("/rooms/", nil, "subject", "s", "link", "https://youtu.be/aaaaaaaaaaa", "max_seconds", "600")
	if status != http.StatusCreated {
		t.Fatalf("open a room: %d %+v", status, a)
	}
	endpoint := fmt.Sprintf("/rooms/%d/videos", a.ID)
	pl := "https://www.youtube.com/playlist?list=PL1234567890abcdef"
	if status, _ := guest.post(endpoint, nil, "link", pl); status != http.StatusUnprocessableEntity {
		t.Errorf("guest playlist status: %d", status)
	}
	if status, _ := host.post(endpoint, nil, "link", pl); status != http.StatusCreated {
		t.Fatalf("host playlist status: %d", status)
	}
	if p := host.form(fmt.Sprintf("/rooms/%d/queue/clear", a.ID)); p.status != http.StatusOK {
		t.Fatalf("host clear queue: %d", p.status)
	}
	if status, _ := host.post(endpoint, nil, "link", "https://youtu.be/ccccccccccc?list=PL1234567890abcdef", "playlist", "1"); status != http.StatusCreated {
		t.Fatalf("host youtu.be playlist status: %d", status)
	}
	settings := s.store.Settings()
	settings.RoomPlaylists = false
	if err := s.store.SaveSettings(t.Context(), storetest.Admin, settings); err != nil {
		t.Fatal(err)
	}
	if status, _ := host.post(endpoint, nil, "link", pl); status != http.StatusUnprocessableEntity {
		t.Errorf("disabled playlist status: %d", status)
	}
}
