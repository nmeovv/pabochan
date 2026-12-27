package web_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/rawizhere/pabochan/internal/board"
	"github.com/rawizhere/pabochan/internal/store/storetest"
)

func TestWebPollsAndURLUploads(t *testing.T) {
	settings := storetest.Relaxed()
	settings.Polls = true
	settings.URLUploads = true
	s := newSite(t, settings)
	b := s.browser()

	// Create a thread with an in-post poll.
	status, ans := b.post("/kpop/", nil,
		"subject", "Опрос",
		"body", "Текст поста\n#poll Кого слушаем? | aespa | IVE",
	)
	if status != http.StatusCreated || ans.ID == 0 {
		t.Fatalf("create poll thread: status=%d ans=%+v", status, ans)
	}
	postID := ans.ID

	p := b.get(fmt.Sprintf("/kpop/%d", postID))
	if p.status != http.StatusOK || !strings.Contains(p.body, "Кого слушаем?") || !strings.Contains(p.body, "aespa") {
		t.Fatalf("render poll thread: status=%d", p.status)
	}
	if strings.Contains(p.body, "#poll Кого слушаем?") {
		t.Fatal("raw #poll line should be stripped from body")
	}

	post, err := s.store.Post(t.Context(), postID)
	if err != nil || post.Poll == nil || len(post.Poll.Options) != 2 {
		t.Fatalf("load poll post: %v, poll=%#v", err, post.Poll)
	}
	opt1, opt2 := post.Poll.Options[0].ID, post.Poll.Options[1].ID

	// Plain form POST (no JS) votes and redirects back to the thread.
	p = b.form(fmt.Sprintf("/posts/%d/poll", postID), "option", fmt.Sprint(opt1))
	if p.status != http.StatusOK || !strings.Contains(p.body, "1 (100%)") {
		t.Fatalf("plain vote: status=%d url=%s", p.status, p.url)
	}

	// JSON POST switches the vote and returns updated poll JSON.
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost,
		s.url+fmt.Sprintf("/posts/%d/poll", postID),
		strings.NewReader("option="+fmt.Sprint(opt2)))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := b.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("json vote status=%d", resp.StatusCode)
	}
	var poll board.Poll
	if err := json.NewDecoder(resp.Body).Decode(&poll); err != nil {
		t.Fatal(err)
	}
	if poll.Total != 1 || poll.Options[0].Votes != 0 || poll.Options[1].Votes != 1 {
		t.Fatalf("json poll = %#v", poll)
	}

	if p := b.multipart(fmt.Sprintf("/kpop/%d", postID), "files", photo(), "body", "#poll Question? | Only"); p.status != http.StatusUnprocessableEntity || !strings.Contains(p.body, "В опросе должно быть от 2 до 10 вариантов.") {
		t.Fatal(p.status)
	}
	state := b.get(fmt.Sprintf("/events/%d/state?ids=%d", postID, postID))
	var posts map[int64]struct{ Poll board.Poll }
	if state.status != http.StatusOK || json.Unmarshal([]byte(state.body), &posts) != nil || posts[postID].Poll.Total != 1 {
		t.Fatal(state)
	}
	status, ans = b.post(fmt.Sprintf("/kpop/%d", postID), nil, "body", "#poll Question? | Only")
	if status != http.StatusUnprocessableEntity || ans.Error != "В опросе должно быть от 2 до 10 вариантов." {
		t.Fatal(status, ans)
	}
	// URL upload rejects non-allowlisted host and invalid rotation cleanly.
	status, ans = b.post(fmt.Sprintf("/kpop/%d", postID), nil,
		"video_url", "https://evil.example/video.mp4",
	)
	if status != http.StatusUnprocessableEntity || !strings.Contains(ans.Error, "Поддерживаются только ссылки") {
		t.Fatalf("bad url: status=%d ans=%+v", status, ans)
	}

	status, ans = b.post(fmt.Sprintf("/kpop/%d", postID), nil,
		"video_url", "https://x.com/user/status/1234567890",
		"video_rotate", "45",
	)
	if status != http.StatusUnprocessableEntity || !strings.Contains(ans.Error, "Поворот видео") {
		t.Fatalf("bad rotation: status=%d ans=%+v", status, ans)
	}

	// Disabling URLUploads rejects video_url.
	settings.URLUploads = false
	if err := s.store.SaveSettings(t.Context(), storetest.Admin, settings); err != nil {
		t.Fatal(err)
	}
	status, ans = b.post(fmt.Sprintf("/kpop/%d", postID), nil,
		"video_url", "https://x.com/user/status/1234567890",
	)
	if status != http.StatusUnprocessableEntity || !strings.Contains(ans.Error, "выключена") {
		t.Fatalf("disabled url uploads: status=%d ans=%+v", status, ans)
	}
}
