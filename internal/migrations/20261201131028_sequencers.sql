-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS sequencers (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    model VARCHAR(255) NOT NULL,
    brand VARCHAR(255) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_sequencers_lower_brand ON sequencers (LOWER(brand));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS sequencers;
-- +goose StatementEnd
