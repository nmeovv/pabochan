-- +goose Up
CREATE INDEX telegram_inbox_queue ON telegram_inbox (chat_id, update_id) WHERE failed_at IS NULL;

-- +goose Down
DROP INDEX telegram_inbox_queue;
