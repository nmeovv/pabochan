-- +goose Up
ALTER TABLE files
    ADD COLUMN codec text NOT NULL DEFAULT '',
    ADD COLUMN has_audio boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE files DROP COLUMN has_audio, DROP COLUMN codec;
