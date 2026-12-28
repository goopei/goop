-- +goose Up
-- +goose StatementBegin
-- One activity a user started. data holds the kind's own inputs and state; only the kind's code
-- reads it.
CREATE TABLE threads (
    id text PRIMARY KEY,
    user_id text NOT NULL REFERENCES users (id),
    kind text NOT NULL,
    title text NOT NULL,
    data jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE threads;
-- +goose StatementEnd
