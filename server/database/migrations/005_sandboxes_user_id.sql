-- +goose Up
-- +goose StatementBegin
-- Who the sandbox belongs to. Nullable only for the sandboxes made before users existed.
ALTER TABLE sandboxes ADD COLUMN user_id text REFERENCES users (id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE sandboxes DROP COLUMN user_id;
-- +goose StatementEnd
