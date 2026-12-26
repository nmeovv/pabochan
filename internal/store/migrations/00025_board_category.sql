-- +goose Up
ALTER TABLE boards ALTER COLUMN category SET DEFAULT '';

-- +goose Down
ALTER TABLE boards ALTER COLUMN category DROP DEFAULT;
