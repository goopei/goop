-- +goose Up
-- +goose StatementBegin
ALTER TABLE workspaces RENAME TO sandboxes;
ALTER INDEX idx_workspaces_id RENAME TO idx_sandboxes_id;
ALTER INDEX idx_workspaces_idempotency_key RENAME TO idx_sandboxes_idempotency_key;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE sandboxes RENAME TO workspaces;
ALTER INDEX idx_sandboxes_id RENAME TO idx_workspaces_id;
ALTER INDEX idx_sandboxes_idempotency_key RENAME TO idx_workspaces_idempotency_key;
-- +goose StatementEnd
