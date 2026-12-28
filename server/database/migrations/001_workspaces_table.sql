
-- +goose Up
-- +goose StatementBegin
CREATE TABLE workspaces (
    id text PRIMARY KEY,
    idempotency_key text UNIQUE,
    spec jsonb
);

CREATE INDEX idx_workspaces_id ON workspaces (id);
CREATE INDEX idx_workspaces_idempotency_key ON workspaces (idempotency_key);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE workspaces;
-- +goose StatementEnd