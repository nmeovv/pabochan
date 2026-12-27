package telegram

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/rawizhere/pabochan/internal/board"
	"github.com/rawizhere/pabochan/internal/store"
)

// widgetTicks spaces out the edits, because Telegram limits how often a bot writes to a group.
const widgetTicks = 10

func (b *Bot) watchWidget(ctx context.Context) {
	var last widgetHistory
	for ctx.Err() == nil {
		b.waitFor(ctx, b.mayDeliver)
		b.untilDone(ctx, "widget", func(ctx context.Context) error { return b.syncWidget(ctx, &last) })
		pause(ctx, widgetTicks*b.tick)
	}
}

type widgetState struct {
	store.Widget
	previews bool
}

type widgetHistory struct {
	shown   widgetState
	refused widgetState
}

func (b *Bot) syncWidget(ctx context.Context, last *widgetHistory) error {
	if !b.mayDeliver() {
		return nil
	}
	record, err := b.Store.Widget(ctx)
	if errors.Is(err, board.ErrNotFound) {
		*last = widgetHistory{}
		return nil
	}
	if err != nil {
		return err
	}
	w := widgetState{Widget: record}
	if w.Video != "" {
		w.previews = b.Store.Settings().TelegramPreviews
		w.Viewers = b.Viewers(w.RoomID)
	}
	if w == last.refused {
		return nil
	}
	last.refused = widgetState{}
	if w == last.shown {
		return nil
	}
	updated, err := b.showWidget(ctx, w)
	if topicMissing(err) {
		_, err = b.Store.BreakTopic(ctx, store.Delivery{ChatID: w.ChatID, TopicID: w.TopicID})
		return err
	}
	if err != nil && !refused(err) {
		return err
	}
	if err != nil {
		slog.WarnContext(ctx, "telegram: room widget", "room", w.RoomID, "err", err)
		last.refused = w
		return nil
	}
	last.shown = updated
	return nil
}

func (b *Bot) showWidget(ctx context.Context, w widgetState) (widgetState, error) {
	params := b.widgetParams(w)
	if w.MessageID != 0 {
		params["message_id"] = w.MessageID
		err := b.api.call(ctx, "editMessageText", params, nil)
		switch {
		case refusedWith(err, "message to edit not found", "message_id_invalid"):
			if !w.Active {
				return w, nil
			}
			w.MessageID, w.Pinned = 0, false
			delete(params, "message_id")
		case err != nil && !refusedWith(err, "message is not modified"):
			return w, err
		}
	}
	if w.MessageID == 0 {
		var m sentMessage
		params["disable_notification"] = true
		if err := b.api.call(ctx, "sendMessage", params, &m); err != nil {
			return w, err
		}
		w.MessageID = m.ID
		if err := b.Store.SaveWidget(ctx, w.Widget); err != nil {
			_ = b.api.call(context.WithoutCancel(ctx), "deleteMessage", map[string]any{"chat_id": w.ChatID, "message_id": m.ID}, nil)
			return w, err
		}
	}
	if w.Pinned || !w.Active {
		return w, nil
	}
	err := b.api.call(ctx, "pinChatMessage", map[string]any{"chat_id": w.ChatID, "message_id": w.MessageID, "disable_notification": true}, nil)
	if err != nil {
		return w, err
	}
	w.Pinned = true
	return w, b.Store.SaveWidget(ctx, w.Widget)
}

func (b *Bot) widgetParams(w widgetState) map[string]any {
	r := &rich{}
	preview := map[string]any{"is_disabled": true}
	if w.Video == "" {
		r.write("Nothing is playing right now")
	} else {
		r.write("Now watching: ")
		r.span("bold", "", w.Title)
		r.write("\n" + board.Clock(w.Seconds))
		if w.Queued > 0 {
			r.write(fmt.Sprintf(" · %d more in queue", w.Queued))
		}
		if w.Viewers > 0 {
			r.write(fmt.Sprintf(" · %d watching", w.Viewers))
		}
		if w.previews {
			preview = map[string]any{"url": "https://www.youtube.com/watch?v=" + w.Video, "prefer_large_media": true}
		}
	}
	params := address(store.Delivery{ChatID: w.ChatID, TopicID: w.TopicID}, 0)
	params["text"], params["entities"], params["link_preview_options"] = r.text.String(), r.trimmed(), preview
	if url := fmt.Sprintf("%s/rooms/%d", b.SiteURL, w.RoomID); linkable(url) {
		params["reply_markup"] = map[string]any{"inline_keyboard": [][]map[string]string{{{"text": "[Join us]", "url": url}}}}
	}
	return params
}

func refusedWith(err error, texts ...string) bool {
	api, ok := errors.AsType[*APIError](err)
	if !ok || api.Code != 400 {
		return false
	}
	msg := strings.ToLower(api.Description)
	for _, text := range texts {
		if strings.Contains(msg, text) {
			return true
		}
	}
	return false
}
