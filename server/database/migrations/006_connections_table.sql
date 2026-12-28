-- +goose Up
-- +goose StatementBegin
-- A browser session's sign-in to an outside service (server/api-server/internal/connect). session is a
-- hash of the session cookie; the tokens are encrypted by the API server.
CREATE TABLE connections (
    session text NOT NULL,
    service text NOT NULL,
    account text NOT NULL,
    access_token bytea NOT NULL,
    refresh_token bytea NOT NULL,
    access_expires_at timestamptz,
    refresh_expires_at timestamptz,
    PRIMARY KEY (session, service)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE connections;
-- +goose StatementEnd
