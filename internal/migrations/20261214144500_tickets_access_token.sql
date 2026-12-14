-- +goose Up
-- +goose StatementBegin
ALTER TABLE tickets
    ADD COLUMN IF NOT EXISTS access_token_hash TEXT NOT NULL UNIQUE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE tickets DROP COLUMN IF EXISTS access_token_hash;
-- +goose StatementEnd
