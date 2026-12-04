-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS microorganisms (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    taxon VARCHAR(25) NOT NULL,
    species VARCHAR(255) NOT NULL,
    variety JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_microorganisms_lower_species ON microorganisms (LOWER(species));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS microorganisms;
-- +goose StatementEnd