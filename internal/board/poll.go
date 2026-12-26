package board

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	MinPollOptions  = 2
	MaxPollOptions  = 10
	MaxPollQuestion = 200
	MaxPollOption   = 100
)

type Poll struct {
	ID       int64        `json:"id"`
	PostID   int64        `json:"post_id"`
	Question string       `json:"question"`
	Total    int          `json:"total"`
	Options  []PollOption `json:"options"`
}

type PollOption struct {
	ID       int64  `json:"id"`
	Position int    `json:"position"`
	Label    string `json:"label"`
	Votes    int    `json:"votes"`
}

type NewPoll struct {
	Question string
	Options  []string
}

// PollPercent returns the rounded percentage of votes for an option.
func PollPercent(votes, total int) int {
	if total <= 0 || votes <= 0 {
		return 0
	}
	return (votes*100 + total/2) / total
}

// ParsePoll extracts a single "#poll Question | Option 1 | Option 2" line from body.
func ParsePoll(body string) (string, *NewPoll, error) {
	lines := strings.Split(body, "\n")
	var kept []string
	var poll *NewPoll
	for _, line := range lines {
		rest, ok := cutPollDirective(line)
		if !ok {
			kept = append(kept, line)
			continue
		}
		if poll != nil {
			return "", nil, Invalid("В посте может быть только один опрос.")
		}
		parsed, err := parsePollSpec(rest)
		if err != nil {
			return "", nil, err
		}
		poll = parsed
	}
	if poll == nil {
		return body, nil, nil
	}
	return NormalizeBody(strings.Join(kept, "\n")), poll, nil
}

func cutPollDirective(line string) (string, bool) {
	trimmed := strings.TrimSpace(line)
	if len(trimmed) < len("#poll") || !strings.EqualFold(trimmed[:len("#poll")], "#poll") {
		return "", false
	}
	rest := trimmed[len("#poll"):]
	if rest != "" && rest[0] != ' ' && rest[0] != '\t' {
		return "", false
	}
	return strings.TrimSpace(rest), true
}

func parsePollSpec(spec string) (*NewPoll, error) {
	parts := strings.Split(spec, "|")
	question := NormalizeLine(parts[0])
	switch {
	case question == "":
		return nil, Invalid("Укажите вопрос опроса.")
	case utf8.RuneCountInString(question) > MaxPollQuestion:
		return nil, Invalid(fmt.Sprintf("Вопрос опроса длиннее %d символов.", MaxPollQuestion))
	}
	rawOptions := parts[1:]
	if len(rawOptions) < MinPollOptions || len(rawOptions) > MaxPollOptions {
		return nil, Invalid(fmt.Sprintf("В опросе должно быть от %d до %d вариантов.", MinPollOptions, MaxPollOptions))
	}
	options := make([]string, len(rawOptions))
	for i, raw := range rawOptions {
		label := NormalizeLine(raw)
		switch {
		case label == "":
			return nil, Invalid("Вариант опроса не может быть пустым.")
		case utf8.RuneCountInString(label) > MaxPollOption:
			return nil, Invalid(fmt.Sprintf("Вариант опроса длиннее %d символов.", MaxPollOption))
		}
		options[i] = label
	}
	return &NewPoll{Question: question, Options: options}, nil
}
