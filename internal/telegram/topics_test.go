package telegram

import (
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/rawizhere/pabochan/internal/board"
	"github.com/rawizhere/pabochan/internal/store"
	"github.com/rawizhere/pabochan/internal/store/storetest"
)

func forum(t *testing.T) (*world, *Bot) {
	t.Helper()
	w := newWorld(t)
	w.link()
	w.options(func(o *store.BridgeOptions) { o.ThreadTopics = true; o.RoomTopics = true; o.NowWatching = true })
	b := w.bot()
	if err := b.connect(t.Context()); err != nil {
		t.Fatal(err)
	}
	return w, b
}

func TestForumTopic(t *testing.T) {
	ctx := t.Context()
	w, b := forum(t)
	op := w.create(0, "Music", "First")
	if err := b.SetTopic(ctx, nil, op.ID, true); !errors.Is(err, board.ErrForbidden) {
		t.Fatal(err)
	}
	if err := b.SetTopic(ctx, storetest.Admin, op.ID, true); err != nil {
		t.Fatal(err)
	}
	topic, err := w.store.Topic(ctx, op.ID)
	if err != nil || !topic.Enabled {
		t.Fatal(topic, err)
	}
	w.run()
	w.create(op.ID, "", "Second")
	for _, m := range w.sent(2) {
		if m.params["message_thread_id"] != float64(topic.TopicID) || m.params["reply_parameters"] != nil {
			t.Fatal(m)
		}
	}
	ignored := w.api.say(5, map[string]any{"text": "private", "is_topic_message": true, "message_thread_id": 777})
	msg := w.api.say(5, map[string]any{"text": "third", "is_topic_message": true, "message_thread_id": topic.TopicID})
	if p := w.published(msg); p.ThreadID != op.ID || p.Body != "third" {
		t.Fatal(p)
	}
	if _, err = w.store.PostByMessage(ctx, chatID, ignored); !errors.Is(err, board.ErrNotFound) {
		t.Fatal(err)
	}
	if err = w.store.SetThreadFlags(ctx, storetest.Admin, op.ID, false, true); err != nil {
		t.Fatal(err)
	}
	if m := w.sent(3)[2]; m.method != "closeForumTopic" {
		t.Fatal(m)
	}
}

func TestSharedRoomTopic(t *testing.T) {
	ctx := t.Context()
	w, b := forum(t)
	settings := w.store.Settings()
	settings.Rooms = true
	if err := w.store.SaveSettings(ctx, storetest.Admin, settings); err != nil {
		t.Fatal(err)
	}
	all, err := w.store.Rooms(ctx)
	if err != nil || len(all) != 1 {
		t.Fatal(all, err)
	}
	id := all[0].ID
	if err = w.store.RestRoom(ctx, id); err != nil {
		t.Fatal(err)
	}
	for _, title := range []string{"First", "Second"} {
		if err = w.store.AddVideo(ctx, store.NewPost{Board: board.RoomsSlug, ThreadID: id, Actor: []byte("a"), Poster: []byte("a"), Video: &board.Video{Video: title, Title: title, Seconds: 600}}); err != nil {
			t.Fatal(err)
		}
	}
	if err = b.SetTopic(ctx, storetest.Admin, id, true); err != nil {
		t.Fatal(err)
	}
	topic, err := w.store.Topic(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	var viewers atomic.Int32
	viewers.Store(2)
	bot := w.bot()
	var reads atomic.Int32
	bot.Viewers = func(int64) int { reads.Add(1); return int(viewers.Load()) }
	w.runBot(bot)
	w.sent(1)
	msg := w.api.say(5, map[string]any{"text": "hello", "is_topic_message": true, "message_thread_id": topic.TopicID})
	if p := w.published(msg); p.ThreadID != id || p.Board != board.RoomsSlug {
		t.Fatal(p)
	}
	waitCall := func(method, text string) request {
		t.Helper()
		var found request
		w.wait(method+" "+text, func() bool {
			for _, m := range w.api.requests() {
				if m.method == method && strings.HasPrefix(m.text(), text) {
					found = m
				}
			}
			return found.method != ""
		})
		return found
	}
	if m := waitCall("sendMessage", "Nothing is playing"); m.params["message_thread_id"] != float64(topic.TopicID) || m.params["disable_notification"] != true {
		t.Fatal(m)
	}
	pinned := waitCall("pinChatMessage", "").params["message_id"]
	if err = w.store.WakeRoom(ctx, id); err != nil {
		t.Fatal(err)
	}
	m := waitCall("editMessageText", "Now watching: First\n10:00 · 1 more in queue · 2 watching")
	if markup := fmt.Sprint(m.params["reply_markup"]); m.params["message_id"] != pinned || !strings.Contains(markup, fmt.Sprintf("https://chan.test/rooms/%d", id)) {
		t.Fatal(m)
	}
	viewers.Store(3)
	if call := waitCall("editMessageText", "Now watching: First\n10:00 · 1 more in queue · 3 watching"); call.params["message_id"] != pinned {
		t.Fatal(call)
	}
	settings.TelegramPreviews = false
	if err := w.store.SaveSettings(ctx, storetest.Admin, settings); err != nil {
		t.Fatal(err)
	}
	w.wait("preview disabled without changing video", func() bool {
		for _, call := range w.api.requests() {
			opts, _ := call.params["link_preview_options"].(map[string]any)
			if call.method == "editMessageText" && call.params["message_id"] == pinned && opts["is_disabled"] == true && strings.HasPrefix(call.text(), "Now watching: First") {
				return true
			}
		}
		return false
	})
	before := reads.Load()
	w.wait("unchanged widget", func() bool { return reads.Load() >= before+2 })
	edits := 0
	for _, call := range w.api.requests() {
		if call.method == "editMessageText" && call.params["message_id"] == pinned && strings.HasPrefix(call.text(), "Now watching: First") {
			edits++
		}
	}
	if edits != 3 {
		t.Fatalf("got %d edits, want one each for video, viewers and previews", edits)
	}
	w.api.setRefuse(func(method string, params map[string]any) string {
		if method == "editMessageText" && params["message_id"] == pinned {
			return `{"ok":false,"error_code":400,"description":"Bad Request: message to edit not found"}`
		}
		return ""
	})
	if all, err = w.store.Rooms(ctx); err != nil {
		t.Fatal(err)
	}
	if err = w.store.EndVideo(ctx, all[0]); err != nil {
		t.Fatal(err)
	}
	waitCall("sendMessage", "Now watching: Second")
	w.wait("new pin", func() bool {
		s, err := w.store.Widget(ctx)
		return err == nil && s.Pinned && float64(s.MessageID) != pinned
	})
	for i, on := range []bool{false, true} {
		settings.Rooms = on
		if err = w.store.SaveSettings(ctx, storetest.Admin, settings); err != nil {
			t.Fatal(err)
		}
		link, err := w.store.ChatReactions(ctx, chatID, msg, []byte("actor"), map[string]int{"🔥": 1})
		if err != nil || (link.ThreadID == id) != on {
			t.Fatal(link, err)
		}
		waitCall([]string{"closeForumTopic", "reopenForumTopic"}[i], "")
		if !on {
			waitCall("editMessageText", "Nothing is playing")
		}
	}
}

func TestDeletedForumTopicDoesNotBlockGeneral(t *testing.T) {
	ctx := t.Context()
	w, b := forum(t)
	op := w.create(0, "Topic", "Message")
	if err := b.SetTopic(ctx, storetest.Admin, op.ID, true); err != nil {
		t.Fatal(err)
	}
	w.api.setRefuse(func(method string, params map[string]any) string {
		if method == "sendMessage" && params["message_thread_id"] != nil {
			return `{"ok":false,"error_code":400,"description":"Bad Request: message thread not found"}`
		}
		return ""
	})
	w.create(op.ID, "", "Another message")
	w.post("General")
	w.run()
	if m := w.sent(1)[0]; m.params["message_thread_id"] != nil || !strings.Contains(m.text(), "General") {
		t.Fatal(m)
	}
	topics, err := w.store.Topics(ctx, "kpop")
	if err != nil || len(topics) != 1 || !topics[0].Broken {
		t.Fatal(topics, err)
	}
	w.api.setRefuse(nil)
	if err = b.SetTopic(ctx, storetest.Admin, op.ID, false); err != nil {
		t.Fatal(err)
	}
	if err = b.SetTopic(ctx, storetest.Admin, op.ID, true); err != nil {
		t.Fatal(err)
	}
	if m := w.sent(2)[1]; m.params["message_thread_id"] == float64(topics[0].TopicID) {
		t.Fatal(m)
	}
}

func TestArchiveRoomClosesForumTopic(t *testing.T) {
	ctx := t.Context()
	w, b := forum(t)
	settings := w.store.Settings()
	settings.Rooms = true
	if err := w.store.SaveSettings(ctx, storetest.Admin, settings); err != nil {
		t.Fatal(err)
	}
	host := store.RoomActor{Actor: []byte("host"), Poster: []byte("host")}
	id, err := w.store.CreatePost(ctx, store.NewPost{Board: board.RoomsSlug, Subject: "Movie", Body: "Video", Actor: host.Actor, Poster: host.Poster, Room: &store.NewRoom{MaxSeconds: 600}, Video: &board.Video{Video: "video", Title: "Movie", Seconds: 60}})
	if err != nil {
		t.Fatal(err)
	}
	if err = b.SetTopic(ctx, storetest.Admin, id, true); err != nil {
		t.Fatal(err)
	}
	if err = w.store.ArchiveRoom(ctx, id, host); err != nil {
		t.Fatal(err)
	}
	w.run()
	sent := w.sent(2)
	if sent[0].method != "sendMessage" || sent[1].method != "closeForumTopic" || sent[0].params["message_thread_id"] != sent[1].params["message_thread_id"] {
		t.Fatal(sent)
	}
}

func TestDeleteThreadClosesTopic(t *testing.T) {
	ctx := t.Context()
	w, b := forum(t)
	op := w.create(0, "Topic", "Message")
	if err := b.SetTopic(ctx, storetest.Admin, op.ID, true); err != nil {
		t.Fatal(err)
	}
	w.create(op.ID, "", "Keep this reply")
	w.run()
	w.wait("both posts delivered", func() bool {
		q, err := w.store.TelegramQueue(ctx)
		return err == nil && q.Waiting == 0 && q.Failed == 0
	})
	if _, err := w.store.Moderate(ctx, storetest.Admin, op.ID, store.Verdict{Delete: true}); err != nil {
		t.Fatal(err)
	}
	if m := w.sent(3)[2]; m.method != "closeForumTopic" {
		t.Fatal(m)
	}
}

func TestDirectTopicFailuresStayRetryable(t *testing.T) {
	ctx := t.Context()
	w := newWorld(t)
	code, err := w.store.NewLinkCode(ctx, storetest.Admin, "kpop", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = w.store.LinkChat(ctx, code, chatID, 77, "Forum"); err != nil {
		t.Fatal(err)
	}
	bridge, err := w.store.Bridge(ctx, "kpop")
	if err != nil {
		t.Fatal(err)
	}
	bridge.ThreadTopics = true
	if _, ok := errors.AsType[board.Invalid](w.store.SetBridgeOptions(ctx, storetest.Admin, "kpop", bridge.BridgeOptions)); !ok {
		t.Fatal("direct topic bridge accepted child topics")
	}
	w.shared, err = w.store.ChatThread(ctx, "kpop")
	if err != nil {
		t.Fatal(err)
	}
	w.post("keep this")
	w.api.setRefuse(func(method string, _ map[string]any) string {
		if method == "sendMessage" {
			return `{"ok":false,"error_code":400,"description":"message thread not found"}`
		}
		return ""
	})
	w.run()
	w.wait("failed delivery", func() bool {
		q, err := w.store.TelegramQueue(ctx)
		return err == nil && q.Failed == 1 && q.LastError != ""
	})
	w.api.setRefuse(nil)
	if err = w.store.RetryFailed(ctx); err != nil {
		t.Fatal(err)
	}
	if m := w.sent(1)[0]; m.params["message_thread_id"] != float64(77) {
		t.Fatal(m)
	}
}

func TestTopicSurvivesLostRightsAndUnlink(t *testing.T) {
	ctx := t.Context()
	w, b := forum(t)
	op := w.create(0, "Music", "First")
	toggle := func(on bool) {
		t.Helper()
		if err := b.SetTopic(ctx, storetest.Admin, op.ID, on); err != nil {
			t.Fatal(err)
		}
	}
	toggle(true)
	w.run()
	id := w.sent(1)[0].params["message_thread_id"]
	w.api.setRefuse(func(method string, _ map[string]any) string {
		if method == "closeForumTopic" {
			return `{"ok":false,"error_code":400,"description":"not enough rights"}`
		}
		return ""
	})
	toggle(false)
	w.wait("permission failure", func() bool { q, err := w.store.TelegramQueue(ctx); return err == nil && q.Failed == 1 })
	w.api.setRefuse(nil)
	toggle(true)
	if m := w.sent(2)[1]; m.method != "reopenForumTopic" || m.params["message_thread_id"] != id {
		t.Fatal(m)
	}
	if err := w.store.Unlink(ctx, storetest.Admin, "kpop"); err != nil {
		t.Fatal(err)
	}
	if m := w.sent(3)[2]; m.method != "closeForumTopic" || m.params["message_thread_id"] != id {
		t.Fatal(m)
	}
	w.link()
	w.options(func(o *store.BridgeOptions) { o.ThreadTopics = true })
	toggle(true)
	if m := w.sent(4)[3]; m.method != "reopenForumTopic" || m.params["message_thread_id"] != id {
		t.Fatal(m)
	}
}

func TestForumCheckPreservesServiceErrors(t *testing.T) {
	w, b := forum(t)
	for _, method := range []string{"getChat", "getChatMember"} {
		w.api.setRefuse(func(name string, _ map[string]any) string {
			if name == method {
				return `{"ok":false,"error_code":503,"description":"unavailable"}`
			}
			return ""
		})
		if api, ok := errors.AsType[*APIError](b.CheckForum(t.Context(), chatID)); !ok || api.Code != 503 {
			t.Fatalf("%s masked a service failure", method)
		}
	}
}
