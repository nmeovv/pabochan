-- +goose Up
ALTER TABLE telegram_topics
    ADD COLUMN widget_message bigint,
    ADD COLUMN widget_pinned boolean NOT NULL DEFAULT false;
DELETE FROM telegram_outbox WHERE video_id IS NOT NULL;

-- +goose Down
ALTER TABLE telegram_topics DROP COLUMN widget_message, DROP COLUMN widget_pinned;
