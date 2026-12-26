package board_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/rawizhere/pabochan/internal/board"
)

func TestParsePoll(t *testing.T) {
	body, poll, err := board.ParsePoll("Привет\n#poll Лучший альбом? | Первый | Второй | Третий\nСпасибо")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if poll == nil {
		t.Fatal("expected poll")
	}
	if body != "Привет\nСпасибо" {
		t.Fatalf("clean body = %q, want %q", body, "Привет\nСпасибо")
	}
	if poll.Question != "Лучший альбом?" {
		t.Fatalf("question = %q", poll.Question)
	}
	if len(poll.Options) != 3 || poll.Options[0] != "Первый" || poll.Options[2] != "Третий" {
		t.Fatalf("options = %#v", poll.Options)
	}

	// Poll-only post leaves clean body empty.
	body, poll, err = board.ParsePoll("#POLL Да или нет? | Да | Нет")
	if err != nil || poll == nil || body != "" {
		t.Fatalf("poll-only: body=%q poll=%#v err=%v", body, poll, err)
	}

	// Similar prefix without whitespace is ordinary text.
	body, poll, err = board.ParsePoll("#polling is not a poll")
	if err != nil || poll != nil || body != "#polling is not a poll" {
		t.Fatalf("non-poll: body=%q poll=%#v err=%v", body, poll, err)
	}

	cases := []struct {
		name string
		body string
	}{
		{"empty", "#poll"},
		{"no options", "#poll Вопрос?"},
		{"one option", "#poll Вопрос? | Один"},
		{"too many options", "#poll Вопрос? | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | 11"},
		{"empty option", "#poll Вопрос? | Да |  "},
		{"duplicate polls", "#poll А? | 1 | 2\n#poll Б? | 3 | 4"},
		{"long question", "#poll " + strings.Repeat("а", board.MaxPollQuestion+1) + " | 1 | 2"},
		{"long option", "#poll Вопрос? | " + strings.Repeat("б", board.MaxPollOption+1) + " | 2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := board.ParsePoll(tc.body)
			if _, ok := errors.AsType[board.Invalid](err); !ok {
				t.Fatalf("got err=%v, want board.Invalid", err)
			}
		})
	}
}

func TestPollPercent(t *testing.T) {
	if got := board.PollPercent(0, 0); got != 0 {
		t.Fatalf("0/0 = %d", got)
	}
	if got := board.PollPercent(1, 3); got != 33 {
		t.Fatalf("1/3 = %d", got)
	}
	if got := board.PollPercent(2, 3); got != 67 {
		t.Fatalf("2/3 = %d", got)
	}
}
