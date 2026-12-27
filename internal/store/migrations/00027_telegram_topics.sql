-- +goose Up
ALTER TABLE telegram_bridges
    ADD COLUMN thread_topics boolean NOT NULL DEFAULT false,
    ADD COLUMN room_topics boolean NOT NULL DEFAULT false,
    ADD COLUMN now_watching boolean NOT NULL DEFAULT false;
CREATE UNIQUE INDEX telegram_room_host ON telegram_bridges (room_topics) WHERE room_topics;

CREATE TABLE telegram_topics (
    thread_id bigint PRIMARY KEY REFERENCES threads ON DELETE CASCADE,
    board text NOT NULL,
    chat_id bigint NOT NULL,
    topic_id bigint NOT NULL CHECK (topic_id > 0),
    enabled boolean NOT NULL DEFAULT true,
    broken boolean NOT NULL DEFAULT false,
    last_video bigint,
    UNIQUE (chat_id, topic_id),
    FOREIGN KEY (board) REFERENCES boards ON DELETE CASCADE
);

ALTER TABLE telegram_messages ADD COLUMN topic_id bigint NOT NULL DEFAULT 0;
UPDATE telegram_messages m SET topic_id=b.topic_id FROM telegram_bridges b, posts p, threads t
WHERE b.topic_id <> 0 AND m.chat_id=b.chat_id AND p.id=m.post_id AND t.id=p.thread_id AND t.board=b.board;

ALTER TABLE telegram_outbox DROP CONSTRAINT telegram_outbox_check,
    ADD COLUMN topic_action text CHECK (topic_action IN ('close','reopen')),
    ADD COLUMN video_id bigint REFERENCES room_videos ON DELETE CASCADE,
    ADD CONSTRAINT telegram_outbox_check CHECK (num_nonnulls(post_id,delete_message,topic_action,video_id)=1);

CREATE VIEW telegram_destinations AS
SELECT t.id AS thread_id, b.board, b.chat_id, coalesce(x.topic_id,b.topic_id) AS topic_id,
       t.locked OR t.archived_at IS NOT NULL AS closed, t.id=b.thread_id AS common, x.thread_id IS NOT NULL AS dedicated, b.to_chat, b.to_board, b.media, b.originals
FROM threads t LEFT JOIN telegram_topics x ON x.thread_id=t.id AND x.enabled
JOIN telegram_bridges b ON b.board=coalesce(x.board,t.board)
WHERE b.chat_id IS NOT NULL AND (x.thread_id IS NULL OR
    (NOT x.broken AND x.chat_id=b.chat_id AND
     CASE WHEN t.board='rooms' THEN b.room_topics ELSE b.thread_topics END));
CREATE VIEW telegram_routes AS
SELECT * FROM telegram_destinations WHERE NOT dedicated OR NOT closed;

-- +goose StatementBegin
CREATE FUNCTION telegram_topic_state() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    topic telegram_topics;
    closing boolean;
BEGIN
    IF TG_TABLE_NAME='telegram_topics' THEN
        topic := NEW;
        closing := NOT NEW.enabled;
    ELSE
        SELECT * INTO topic FROM telegram_topics WHERE thread_id=OLD.id AND enabled AND NOT broken;
        IF NOT FOUND THEN RETURN OLD; END IF;
        closing := TG_OP='DELETE' OR NEW.archived_at IS NOT NULL OR NEW.locked;
    END IF;
    IF closing THEN
        DELETE FROM telegram_outbox WHERE chat_id=topic.chat_id AND topic_id=topic.topic_id
            AND (video_id IS NOT NULL OR (TG_TABLE_NAME='telegram_topics' AND post_id IS NOT NULL));
    END IF;
    DELETE FROM telegram_outbox WHERE chat_id=topic.chat_id AND topic_id=topic.topic_id
        AND topic_action IS NOT NULL AND failed_at IS NOT NULL;
    INSERT INTO telegram_outbox(board,chat_id,topic_id,topic_action)
        VALUES(topic.board,topic.chat_id,topic.topic_id,CASE WHEN closing THEN 'close' ELSE 'reopen' END);
    RETURN OLD;
END $$;
-- +goose StatementEnd
CREATE TRIGGER telegram_topic_toggle AFTER UPDATE OF enabled ON telegram_topics FOR EACH ROW
WHEN (OLD.enabled IS DISTINCT FROM NEW.enabled AND NOT OLD.broken AND OLD.chat_id=NEW.chat_id) EXECUTE FUNCTION telegram_topic_state();
CREATE TRIGGER telegram_topic_lock AFTER UPDATE OF locked, archived_at ON threads
FOR EACH ROW WHEN (OLD.locked IS DISTINCT FROM NEW.locked OR OLD.archived_at IS DISTINCT FROM NEW.archived_at)
EXECUTE FUNCTION telegram_topic_state();
CREATE TRIGGER telegram_topic_delete BEFORE DELETE ON threads FOR EACH ROW
WHEN (OLD.archived_at IS NULL) EXECUTE FUNCTION telegram_topic_state();

-- +goose Down
DROP TRIGGER telegram_topic_toggle ON telegram_topics;
DROP TRIGGER telegram_topic_delete ON threads;
DROP TRIGGER telegram_topic_lock ON threads;
DROP FUNCTION telegram_topic_state();
DROP VIEW telegram_routes;
DROP VIEW telegram_destinations;
DELETE FROM telegram_outbox WHERE topic_action IS NOT NULL OR video_id IS NOT NULL;
ALTER TABLE telegram_outbox DROP CONSTRAINT telegram_outbox_check, DROP COLUMN topic_action, DROP COLUMN video_id,
    ADD CONSTRAINT telegram_outbox_check CHECK (num_nonnulls(post_id,delete_message)=1);
ALTER TABLE telegram_messages DROP COLUMN topic_id;
DROP TABLE telegram_topics;
ALTER TABLE telegram_bridges
    DROP COLUMN thread_topics, DROP COLUMN room_topics, DROP COLUMN now_watching;
