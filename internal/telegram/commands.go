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

const (
	nickHelp = "Set a nickname: /nick Name\nRemove it: /nick -\n" +
		"With a tripcode: /nick Name#password, only in a private chat with the bot. The same password on the site gives the same tripcode."
	iconHelp = "Set an icon: /icon name (or an emoji from the pack)\nRemove it: /icon -"
)

// link connects the chat when one of its admins sends the code from the board settings.
func (b *Bot) link(ctx context.Context, chatID int64, m *message, code string) error {
	if m.Chat.Type == "private" {
		return b.say(ctx, chatID, m, "Send this command to the group you want to link.")
	}
	admin, err := b.isChatAdmin(ctx, chatID, m)
	if err != nil {
		return err
	}
	if !admin {
		return b.say(ctx, chatID, m, "Only an admin of the chat can link it.")
	}
	linked, err := b.Store.LinkChat(ctx, code, chatID, m.topic(), m.Chat.Title)
	if errors.Is(err, board.ErrNotFound) {
		return b.say(ctx, chatID, m, "The code is wrong or has expired. Get a new one in the board settings.")
	}
	if invalid, ok := errors.AsType[board.Invalid](err); ok {
		return b.say(ctx, chatID, m, invalid.Error())
	}
	if err != nil {
		return err
	}
	text := fmt.Sprintf("The chat is linked to the board /%s/: %s/%s/\n\nMessages and files from here are published on the public board, "+
		"in the sticky thread of the chat. Posts from that thread arrive here. "+
		"To create another thread, send /thread Subject and write the text on a new line.", linked.Slug, b.SiteURL, linked.Slug)
	if !b.me.Load().ReadsGroup {
		text += "\n\nThe bot's privacy mode is on. Turn it off in @BotFather or make the bot an admin, or it will not see messages."
	}
	return b.say(ctx, chatID, m, text)
}

// isChatAdmin trusts messages sent on behalf of the group, because only admins can send them.
func (b *Bot) isChatAdmin(ctx context.Context, chatID int64, m *message) (bool, error) {
	if m.SenderChat != nil {
		return m.SenderChat.ID == m.Chat.ID, nil
	}
	var member struct {
		Status string `json:"status"`
	}
	err := b.api.call(ctx, "getChatMember", map[string]any{"chat_id": chatID, "user_id": m.From.ID}, &member)
	return member.Status == "creator" || member.Status == "administrator", err
}

// say answers a command. A lost answer is not worth repeating the command.
func (b *Bot) say(ctx context.Context, chatID int64, m *message, text string) error {
	params := map[string]any{
		"chat_id": chatID, "text": text,
		"reply_parameters": map[string]any{"message_id": m.ID, "allow_sending_without_reply": true},
	}
	if topic := m.topic(); topic != 0 {
		params["message_thread_id"] = topic
	}
	if err := b.api.call(ctx, "sendMessage", params, nil); err != nil {
		slog.WarnContext(ctx, "telegram: answer a command", "err", err)
	}
	return nil
}

// nick answers the command that signs the later posts of a chat member.
func (b *Bot) nick(ctx context.Context, chatID int64, m *message, argument string) error {
	switch {
	case !b.Store.Settings().Names:
		return b.say(ctx, chatID, m, "Names are off on the board.")
	case m.SenderChat != nil:
		return b.say(ctx, chatID, m, "You can set a nickname only for yourself, not for a channel or a group.")
	}
	actor := b.Hasher.Telegram(m.From.ID)
	if argument == "-" {
		if err := b.Store.DropNick(ctx, actor); err != nil {
			return err
		}
		return b.say(ctx, chatID, m, "Nickname removed.")
	}
	name, password, err := board.SplitName(argument)
	if password != "" {
		// Even a refused command must not leave the password in the chat.
		hidden := b.hide(ctx, chatID, m)
		if m.Chat.Type != "private" {
			text := "The whole chat saw the password, so the nickname has not changed. Pick another password and send me the command in a private chat: @" + b.Name()
			if !hidden {
				text += "\nDelete the message with the password yourself. I am not allowed to."
			}
			return b.say(ctx, chatID, m, text)
		}
	}
	if invalid, ok := errors.AsType[board.Invalid](err); ok {
		return b.say(ctx, chatID, m, invalid.Error())
	}
	nick := store.Nick{Name: name, Tripcode: b.Hasher.Tripcode(password)}
	if nick.Name == "" && nick.Tripcode == "" {
		return b.showNick(ctx, chatID, m, actor)
	}
	if err := b.Store.SetNick(ctx, actor, nick); err != nil {
		return err
	}
	return b.say(ctx, chatID, m, "Your posts on the board are now signed: "+signature(nick))
}

func (b *Bot) showNick(ctx context.Context, chatID int64, m *message, actor []byte) error {
	nick, err := b.Store.Nick(ctx, actor)
	if errors.Is(err, board.ErrNotFound) || (err == nil && nick.Name == "" && nick.Tripcode == "") {
		return b.say(ctx, chatID, m, "You have no nickname on the board.\n\n"+nickHelp)
	}
	if err != nil {
		return err
	}
	return b.say(ctx, chatID, m, "Your nickname on the board: "+signature(nick)+"\n\n"+nickHelp)
}

func iconList() string {
	names := make([]string, len(board.Icons))
	for i, ic := range board.Icons {
		names[i] = ic.Label
	}
	return strings.Join(names, ", ")
}

// icon answers the command that attaches a group icon to a member's later posts.
func (b *Bot) icon(ctx context.Context, chatID int64, m *message, argument string) error {
	switch {
	case !b.Store.Settings().Icons:
		return b.say(ctx, chatID, m, "Icons are off on the board.")
	case m.SenderChat != nil:
		return b.say(ctx, chatID, m, "You can set an icon only for yourself, not for a channel or a group.")
	}
	actor := b.Hasher.Telegram(m.From.ID)
	if argument == "-" {
		if err := b.Store.SetIcon(ctx, actor, ""); err != nil {
			return err
		}
		return b.say(ctx, chatID, m, "Icon removed.")
	}
	if argument == "" {
		return b.showIcon(ctx, chatID, m, actor)
	}
	ic, ok := iconFromMessage(m, argument)
	if !ok {
		return b.say(ctx, chatID, m, "There is no such icon.\n\nAvailable: "+iconList())
	}
	if err := b.Store.SetIcon(ctx, actor, ic.Slug); err != nil {
		return err
	}
	return b.say(ctx, chatID, m, "Icon on the board: "+ic.Label)
}

func (b *Bot) showIcon(ctx context.Context, chatID int64, m *message, actor []byte) error {
	nick, err := b.Store.Nick(ctx, actor)
	if err != nil && !errors.Is(err, board.ErrNotFound) {
		return err
	}
	if ic, ok := board.FindIcon(nick.Icon); ok {
		return b.say(ctx, chatID, m, "Your icon on the board: "+ic.Label+"\n\n"+iconHelp+"\nAvailable: "+iconList())
	}
	return b.say(ctx, chatID, m, "You have no icon on the board.\n\n"+iconHelp+"\nAvailable: "+iconList())
}

func iconFromMessage(m *message, argument string) (board.Icon, bool) {
	for _, e := range m.Entities {
		if e.Type == "custom_emoji" {
			if ic, ok := board.FindIconByEmojiID(e.CustomEmojiID); ok {
				return ic, true
			}
		}
	}
	return board.MatchIcon(argument)
}

func signature(n store.Nick) string {
	if n.Name == "" {
		return "Anonymous " + n.Tripcode
	}
	return strings.TrimSpace(n.Name + " " + n.Tripcode)
}

func (b *Bot) hide(ctx context.Context, chatID int64, m *message) bool {
	err := b.api.call(ctx, "deleteMessage", map[string]any{"chat_id": chatID, "message_id": m.ID}, nil)
	if err != nil {
		slog.WarnContext(ctx, "telegram: delete a message with a password", "err", err)
	}
	return err == nil
}
