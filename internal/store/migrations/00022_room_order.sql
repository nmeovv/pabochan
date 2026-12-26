-- +goose Up
ALTER TABLE rooms ADD COLUMN repeat_seconds integer NOT NULL DEFAULT 0 CHECK (repeat_seconds >= 0);
ALTER TABLE room_videos ADD COLUMN rank bigint NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE room_videos DROP COLUMN rank;
ALTER TABLE rooms DROP COLUMN repeat_seconds;
