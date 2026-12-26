package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/rawizhere/kpmchan/internal/board"
)

func insertPoll(ctx context.Context, tx pgx.Tx, postID int64, p board.NewPoll) error {
	pollID, err := value[int64](ctx, tx, `INSERT INTO polls (post_id, question) VALUES ($1, $2) RETURNING id`, postID, p.Question)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO poll_options (poll_id, position, label)
		SELECT $1, ord - 1, label
		FROM unnest($2::text[]) WITH ORDINALITY AS o(label, ord)`, pollID, p.Options)
	return err
}

func (s *Store) loadPolls(ctx context.Context, q querier, ids []int64) (map[int64]*board.Poll, error) {
	rows, err := list[struct {
		ID       int64
		PostID   int64
		Question string
	}](ctx, q, `SELECT id, post_id, `+s.visibleText("question")+` AS question FROM polls WHERE post_id = ANY($1)`, ids)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	pollIDs := make([]int64, len(rows))
	byPoll := make(map[int64]*board.Poll, len(rows))
	byPost := make(map[int64]*board.Poll, len(rows))
	for i, r := range rows {
		pollIDs[i] = r.ID
		p := &board.Poll{ID: r.ID, PostID: r.PostID, Question: r.Question}
		byPoll[r.ID] = p
		byPost[r.PostID] = p
	}
	options, err := list[struct {
		PollID   int64
		ID       int64
		Position int
		Label    string
		Votes    int
	}](ctx, q, `SELECT o.poll_id, o.id, o.position, `+s.visibleText("o.label")+` AS label, count(v.actor)::int AS votes
		FROM poll_options o LEFT JOIN poll_votes v ON v.option_id = o.id
		WHERE o.poll_id = ANY($1)
		GROUP BY o.id ORDER BY o.poll_id, o.position`, pollIDs)
	if err != nil {
		return nil, err
	}
	for _, o := range options {
		p := byPoll[o.PollID]
		p.Options = append(p.Options, board.PollOption{ID: o.ID, Position: o.Position, Label: o.Label, Votes: o.Votes})
		p.Total += o.Votes
	}
	return byPost, nil
}

// VotePoll records or updates one visitor's vote on a post's poll.
func (s *Store) VotePoll(ctx context.Context, postID, optionID int64, actor []byte) error {
	if !s.Settings().Polls {
		return board.ErrForbidden
	}
	return s.tx(ctx, func(tx pgx.Tx) error {
		if err := mustAffect(tx.Exec(ctx, `SELECT p.id FROM posts p JOIN threads t ON t.id = p.thread_id
			WHERE p.id = $1 AND NOT t.locked AND t.archived_at IS NULL FOR UPDATE OF p`, postID)); err != nil {
			return err
		}
		pollID, err := value[int64](ctx, tx, `SELECT pl.id FROM polls pl JOIN poll_options o ON o.poll_id = pl.id
			WHERE pl.post_id = $1 AND o.id = $2`, postID, optionID)
		if errors.Is(err, board.ErrNotFound) {
			return board.Invalid("Вариант опроса не найден.")
		}
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO poll_votes (poll_id, option_id, actor) VALUES ($1, $2, $3)
			ON CONFLICT (poll_id, actor) DO UPDATE SET option_id = excluded.option_id, created_at = now()`,
			pollID, optionID, actor)
		return err
	})
}
