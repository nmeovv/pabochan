package telegram

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/rawizhere/pabochan/internal/board"
	"github.com/rawizhere/pabochan/internal/store"
)

func forumError(err error) error {
	if api, ok := errors.AsType[*APIError](err); ok && (api.Code == 400 || api.Code == 403) {
		return board.Invalid("Проверьте доступ бота к группе Telegram.")
	}
	return err
}

func (b *Bot) CheckForum(ctx context.Context, chatID int64) error {
	me := b.me.Load()
	if me == nil || !b.mayDeliver() {
		return board.Invalid("Сначала включите бота Telegram.")
	}
	var chat struct {
		Forum bool `json:"is_forum"`
	}
	if err := b.api.call(ctx, "getChat", map[string]any{"chat_id": chatID}, &chat); err != nil {
		return forumError(err)
	}
	if !chat.Forum {
		return board.Invalid("Проверьте доступ бота и включите темы в группе Telegram.")
	}
	var member struct {
		Manage bool `json:"can_manage_topics"`
	}
	if err := b.api.call(ctx, "getChatMember", map[string]any{"chat_id": chatID, "user_id": me.ID}, &member); err != nil {
		return forumError(err)
	}
	if !member.Manage {
		return board.Invalid("Дайте боту право управлять темами Telegram.")
	}
	return nil
}

func (b *Bot) SetTopic(ctx context.Context, by *board.Staff, id int64, enabled bool) error {
	b.topicMu.Lock()
	defer b.topicMu.Unlock()
	t, err := b.Store.Topic(ctx, id)
	if err != nil {
		return err
	}
	if by.RoleOn(t.Board) < board.Moderator {
		return board.ErrForbidden
	}
	if t.Enabled == enabled && !t.Broken {
		return nil
	}
	if enabled {
		if t.Board == board.RoomsSlug && !b.Store.Settings().Rooms {
			return board.Invalid("Сначала включите комнаты.")
		}
		if t.Closed {
			return board.Invalid("Сначала откройте тред или комнату.")
		}
		if err = b.CheckForum(ctx, t.ChatID); err != nil {
			return err
		}
		if t.TopicID == 0 || t.Broken {
			name := t.Subject
			if name == "" {
				name = fmt.Sprintf("/%s/ №%d", t.Board, id)
			}
			var result struct {
				ID int64 `json:"message_thread_id"`
			}
			ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), callTimeout+10*time.Second)
			defer cancel()
			err = b.api.call(ctx, "createForumTopic", map[string]any{"chat_id": t.ChatID, "name": name}, &result)
			if err != nil || result.ID == 0 {
				slog.WarnContext(ctx, "telegram: create forum topic", "thread", id, "err", err)
				return board.Invalid("Не удалось создать тему Telegram. Проверьте список тем перед повторной попыткой.")
			}
			t.TopicID, t.Broken = result.ID, false
			if err = b.Store.SetTopic(ctx, by, t, true); err != nil {
				_ = b.api.call(ctx, "closeForumTopic", map[string]any{"chat_id": t.ChatID, "message_thread_id": t.TopicID}, nil)
			}
			return err
		}
	}
	return b.Store.SetTopic(ctx, by, t, enabled)
}

func topicMissing(err error) bool {
	api, ok := errors.AsType[*APIError](err)
	if !ok || api.Code != 400 {
		return false
	}
	msg := strings.ToLower(api.Description)
	return strings.Contains(msg, "message thread not found") || strings.Contains(msg, "topic_deleted") || strings.Contains(msg, "topic_id_invalid")
}

func (b *Bot) sendTopicEvent(ctx context.Context, d store.Delivery) error {
	params := address(d, 0)
	if d.VideoID != nil {
		if !b.Store.Settings().Rooms {
			return nil
		}
		r, err := b.Store.Watching(ctx, d)
		if errors.Is(err, board.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		params["text"] = fmt.Sprintf("Now watching: %s\nJoin us: %s/rooms/%d", r.Title, b.SiteURL, r.RoomID)
		params["link_preview_options"] = map[string]bool{"is_disabled": true}
		return b.api.call(ctx, "sendMessage", params, nil)
	}
	var method string
	switch d.TopicAction {
	case store.TopicClose:
		method = "closeForumTopic"
	case store.TopicReopen:
		method = "reopenForumTopic"
	default:
		return fmt.Errorf("unknown topic action %q", d.TopicAction)
	}
	err := b.api.call(ctx, method, params, nil)
	if api, ok := errors.AsType[*APIError](err); ok && strings.Contains(api.Description, "TOPIC_NOT_MODIFIED") {
		return nil
	}
	return err
}
