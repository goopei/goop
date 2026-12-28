-- +goose Up
-- +goose StatementBegin
-- The people who use Goop. Nothing creates rows yet: sign-in will, and what identifies a user to
-- it (an email, a provider's account id) is added with it.
CREATE TABLE users (
    id text PRIMARY KEY,
    created_at timestamptz NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE users;
-- +goose StatementEnd
