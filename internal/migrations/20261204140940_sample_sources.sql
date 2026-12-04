-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS sample_sources (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    names JSONB NOT NULL DEFAULT '{}'::jsonb,
    groups JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS sample_sources;
-- +goose StatementEnd