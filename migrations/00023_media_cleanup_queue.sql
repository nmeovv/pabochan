-- +goose Up
CREATE TABLE media_cleanup_queue (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    file_id bigint NOT NULL DEFAULT 0,
    sha256 text NOT NULL,
    ext text NOT NULL,
    thumb_ext text NOT NULL,
    ready_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX media_cleanup_ready ON media_cleanup_queue (ready_at, id);

-- +goose Down
DROP TABLE media_cleanup_queue;
