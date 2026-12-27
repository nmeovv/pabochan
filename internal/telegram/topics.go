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
		return board.Invalid("Check the bot's access to the Telegram group.")
	}
	return err
}

func (b *Bot) CheckForum(ctx context.Context, chatID int64) error {
	me := b.me.Load()
	if me == nil || !b.mayDeliver() {
		return board.Invalid("Turn on the Telegram bot first.")
	}
	var chat struct {
		Forum bool `json:"is_forum"`
	}
	if err := b.api.call(ctx, "getChat", map[string]any{"chat_id": chatID}, &chat); err != nil {
		return forumError(err)
	}
	if !chat.Forum {
		return board.Invalid("Check the bot's access and enable topics in the Telegram group.")
	}
	var member struct {
		Manage bool `json:"can_manage_topics"`
	}
	if err := b.api.call(ctx, "getChatMember", map[string]any{"chat_id": chatID, "user_id": me.ID}, &member); err != nil {
		return forumError(err)
	}
	if !member.Manage {
		return board.Invalid("Give the bot the right to manage Telegram topics.")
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
			return board.Invalid("Turn on rooms first.")
		}
		if t.Closed {
			return board.Invalid("Reopen the thread or room first.")
		}
		if err = b.CheckForum(ctx, t.ChatID); err != nil {
			return err
		}
		if t.TopicID == 0 || t.Broken {
			name := t.Subject
			if name == "" {
				name = fmt.Sprintf("/%s/ #%d", t.Board, id)
			}
			var result struct {
				ID int64 `json:"message_thread_id"`
			}
			ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), callTimeout+10*time.Second)
			defer cancel()
			err = b.api.call(ctx, "createForumTopic", map[string]any{"chat_id": t.ChatID, "name": name}, &result)
			if err != nil || result.ID == 0 {
				slog.WarnContext(ctx, "telegram: create forum topic", "thread", id, "err", err)
				return board.Invalid("Could not create the Telegram topic. Check the topic list before you try again.")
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
	return refusedWith(err, "message thread not found", "topic_deleted", "topic_id_invalid")
}

func (b *Bot) sendTopicEvent(ctx context.Context, d store.Delivery) error {
	params := address(d, 0)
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
