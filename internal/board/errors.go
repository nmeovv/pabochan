package board

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrForbidden     = errors.New("forbidden")
	ErrCaptchaNeeded = errors.New("captcha needed")
	ErrDuplicate     = errors.New("already processed")
)

// Invalid is a broken rule. Its text is shown to the visitor.
type Invalid string

func (e Invalid) Error() string { return string(e) }

const TooFastFormat = "Too fast. Wait %d s."

// TooFast tells the visitor how long to wait.
type TooFast struct{ Wait time.Duration }

func (e TooFast) Seconds() int { return int(e.Wait.Seconds()) + 1 }

func (e TooFast) Error() string {
	return fmt.Sprintf(TooFastFormat, e.Seconds())
}

// Banned carries the active ban of the author.
type Banned struct{ Ban Ban }

func (e Banned) Error() string {
	return fmt.Sprintf("You are banned until %s UTC. Reason: %s", e.Ban.ExpiresAt.UTC().Format("02.01.2006 15:04"), e.Ban.Reason)
}

// LimitError keeps values separate until the visitor's language is known.
type LimitError struct {
	Format string
	Values []any
}

func Limit(format string, values ...any) error { return LimitError{format, values} }
func (e LimitError) Error() string             { return fmt.Sprintf(e.Format, e.Values...) }
func (e LimitError) Unwrap() error             { return Invalid(e.Error()) }
