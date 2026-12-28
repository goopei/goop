-- +goose Up
-- +goose StatementBegin
ALTER TABLE workspaces ADD COLUMN status jsonb NOT NULL DEFAULT '{}';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE workspaces DROP COLUMN status;
-- +goose StatementEnd
