-- +goose Up
CREATE TABLE polls (
    id bigint PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    post_id bigint NOT NULL UNIQUE REFERENCES posts ON DELETE CASCADE,
    question text NOT NULL
);

CREATE TABLE poll_options (
    id bigint PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    poll_id bigint NOT NULL REFERENCES polls ON DELETE CASCADE,
    position integer NOT NULL CHECK (position >= 0),
    label text NOT NULL,
    UNIQUE (poll_id, position)
);

CREATE TABLE poll_votes (
    poll_id bigint NOT NULL REFERENCES polls ON DELETE CASCADE,
    option_id bigint NOT NULL REFERENCES poll_options ON DELETE CASCADE,
    actor bytea NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (poll_id, actor)
);

CREATE INDEX poll_votes_option_idx ON poll_votes (option_id);

-- +goose Down
DROP TABLE poll_votes;
DROP TABLE poll_options;
DROP TABLE polls;
