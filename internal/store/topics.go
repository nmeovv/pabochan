package store

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/rawizhere/pabochan/internal/board"
)

const topicHost = `b.chat_id IS NOT NULL AND b.thread_id IS DISTINCT FROM t.id
 AND ((b.board=t.board AND b.thread_topics) OR (t.board='` + board.RoomsSlug + `' AND b.room_topics))`

func (o BridgeOptions) AllowsTopic(slug string) bool {
	if slug == board.RoomsSlug {
		return o.RoomTopics
	}
	return o.ThreadTopics
}

type Topic struct {
	ThreadID, ChatID, TopicID int64
	Board, Subject            string
	Enabled, Broken, Closed   bool
}

func (s *Store) Topics(ctx context.Context, slug string) ([]Topic, error) {
	return list[Topic](ctx, s.pool, `SELECT t.id AS thread_id,x.chat_id,x.topic_id,t.board,`+s.visibleText("t.subject")+` AS subject,
		x.enabled,x.broken,t.locked OR t.archived_at IS NOT NULL AS closed
		FROM telegram_topics x JOIN threads t ON t.id=x.thread_id JOIN telegram_bridges b ON b.board=x.board AND b.chat_id=x.chat_id WHERE x.board=$1 AND b.thread_id IS DISTINCT FROM t.id ORDER BY t.id DESC`, slug)
}

func (s *Store) Topic(ctx context.Context, id int64) (Topic, error) {
	return one[Topic](ctx, s.pool, `SELECT t.id AS thread_id,b.chat_id,coalesce(x.topic_id,0) AS topic_id,t.board,
		`+s.visibleText("t.subject")+` AS subject,coalesce(x.enabled,false) AS enabled,coalesce(x.broken,false) AS broken,
		t.locked OR t.archived_at IS NOT NULL AS closed
		FROM threads t JOIN telegram_bridges b ON `+topicHost+`
		LEFT JOIN telegram_topics x ON x.thread_id=t.id AND x.chat_id=b.chat_id
		WHERE t.id=$1`, id)
}

func (s *Store) SetTopic(ctx context.Context, by *board.Staff, topic Topic, enabled bool) error {
	if by.RoleOn(topic.Board) < board.Moderator {
		return board.ErrForbidden
	}
	return s.tx(ctx, func(tx pgx.Tx) error {
		slug, err := value[string](ctx, tx, `SELECT b.board FROM threads t JOIN telegram_bridges b ON `+topicHost+`
			WHERE t.id=$1 AND t.board=$2 AND b.chat_id=$3
			AND (NOT $4 OR (NOT t.locked AND t.archived_at IS NULL)) FOR UPDATE OF t,b`, topic.ThreadID, topic.Board, topic.ChatID, enabled)
		if err != nil {
			return err
		}
		created, err := value[bool](ctx, tx, `SELECT NOT EXISTS(SELECT FROM telegram_topics WHERE thread_id=$1 AND topic_id=$2 AND chat_id=$3)`, topic.ThreadID, topic.TopicID, topic.ChatID)
		if err != nil {
			return err
		}
		if created && !enabled {
			return board.ErrNotFound
		}
		_, err = tx.Exec(ctx, `INSERT INTO telegram_topics(thread_id,board,chat_id,topic_id,enabled,last_video)
			VALUES($1,$2,$3,$4,$5,(SELECT v.id FROM room_videos v JOIN rooms r ON r.id=v.room_id WHERE v.room_id=$1 AND v.state='playing' AND r.paused_at IS NULL))
			ON CONFLICT(thread_id) DO UPDATE SET enabled=excluded.enabled,
			broken=telegram_topics.broken AND telegram_topics.topic_id=excluded.topic_id AND telegram_topics.chat_id=excluded.chat_id,
			board=excluded.board,chat_id=excluded.chat_id,
			topic_id=excluded.topic_id,last_video=coalesce(excluded.last_video,telegram_topics.last_video)`, topic.ThreadID, slug, topic.ChatID, topic.TopicID, enabled)
		if err != nil {
			return err
		}
		if created {
			_, err = tx.Exec(ctx, `INSERT INTO telegram_outbox(board,chat_id,topic_id,post_id,media,originals)
				SELECT board,chat_id,topic_id,thread_id,media,originals FROM telegram_routes WHERE thread_id=$1 AND dedicated AND to_chat<>'none'`, topic.ThreadID)
			if err != nil {
				return err
			}
		}
		return logAction(ctx, tx, by, "Тема Telegram", &topic.Board, &topic.ThreadID, yesNo(enabled))
	})
}

func (s *Store) TopicBridge(ctx context.Context, chatID, topicID int64) (Bridge, error) {
	route, err := one[struct {
		Bridge
		Destination string
		Target      int64
	}](ctx, s.pool, `SELECT `+bridgeColumns+`,t.board AS destination,t.id AS target
		FROM telegram_routes x JOIN threads t ON t.id=x.thread_id JOIN telegram_bridges b ON b.board=x.board
		WHERE x.chat_id=$1 AND x.topic_id=$2 AND x.dedicated`, chatID, topicID)
	route.Board, route.DedicatedThreadID, route.TopicID = route.Destination, route.Target, topicID
	return route.Bridge, err
}

func (s *Store) BreakTopic(ctx context.Context, d Delivery) (bool, error) {
	var found bool
	err := s.tx(ctx, func(tx pgx.Tx) error {
		var err error
		found, err = value[bool](ctx, tx, `WITH broken AS (
			UPDATE telegram_topics SET broken=true WHERE chat_id=$1 AND topic_id=$2 RETURNING thread_id
			) , discarded AS (DELETE FROM telegram_outbox WHERE chat_id=$1 AND topic_id=$2 AND delete_message IS NULL
			AND EXISTS (SELECT FROM broken)) SELECT EXISTS(SELECT FROM broken)`, d.ChatID, d.TopicID)
		return err
	})
	return found, err
}

func (s *Store) QueueWatching(ctx context.Context, roomID, videoID int64) error {
	if s.Settings().Telegram == board.TelegramOff {
		return nil
	}
	_, err := s.pool.Exec(ctx, `WITH changed AS (
		UPDATE telegram_topics x SET last_video=$2 FROM telegram_routes a JOIN telegram_bridges b ON b.board=a.board,threads t,room_videos v
		WHERE x.thread_id=$1 AND a.thread_id=x.thread_id AND a.dedicated AND b.now_watching
		AND b.to_chat<>'none' AND t.id=x.thread_id AND t.board='`+board.RoomsSlug+`' AND t.sticky AND t.archived_at IS NULL
		AND v.id=$2 AND v.room_id=t.id AND v.state='playing' AND x.last_video IS DISTINCT FROM $2
		RETURNING x.board,x.chat_id,x.topic_id)
		INSERT INTO telegram_outbox(board,chat_id,topic_id,video_id) SELECT board,chat_id,topic_id,$2 FROM changed`, roomID, videoID)
	return err
}

type PlayingVideo struct {
	RoomID int64
	Title  string
}

func (s *Store) Watching(ctx context.Context, d Delivery) (PlayingVideo, error) {
	return one[PlayingVideo](ctx, s.pool, `SELECT v.room_id,v.title FROM room_videos v JOIN rooms r ON r.id=v.room_id
		JOIN telegram_routes x ON x.thread_id=r.id JOIN telegram_bridges b ON b.board=x.board
		WHERE v.id=$1 AND v.state='playing' AND r.paused_at IS NULL AND x.dedicated AND x.chat_id=$2 AND x.topic_id=$3
		AND b.now_watching AND b.to_chat<>'none'`, d.VideoID, d.ChatID, d.TopicID)
}

func (s *Store) MatchDeliveryDestination(ctx context.Context, d Delivery, threadID int64) (threadOnly bool, err error) {
	return value[bool](ctx, s.pool, `SELECT dedicated OR coalesce(common,false) FROM telegram_destinations
		WHERE thread_id=$1 AND chat_id=$2 AND topic_id=$3 AND to_chat<>'none'`, threadID, d.ChatID, d.TopicID)
}

func toggleRoomTopics(ctx context.Context, tx pgx.Tx, enabled bool) error {
	_, err := tx.Exec(ctx, `WITH targets AS (
 SELECT x.board,x.chat_id,x.topic_id FROM telegram_routes x JOIN rooms r ON r.id=x.thread_id WHERE x.dedicated
 ), discarded AS (
 DELETE FROM telegram_outbox o USING targets t WHERE o.chat_id=t.chat_id AND o.topic_id=t.topic_id
 AND (o.video_id IS NOT NULL OR (o.topic_action IS NOT NULL AND o.failed_at IS NOT NULL))
 )
 INSERT INTO telegram_outbox(board,chat_id,topic_id,topic_action)
 SELECT board,chat_id,topic_id,CASE WHEN $1 THEN 'reopen' ELSE 'close' END FROM targets`, enabled)
	return err
}
