-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS health_services (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    name VARCHAR(255) NOT NULL UNIQUE,
    type VARCHAR(20) NOT NULL,
    country_id BIGINT NOT NULL REFERENCES countries(id),
    city VARCHAR(255),
    contactant VARCHAR(255),
    contact_email VARCHAR(255),
    contact_phone VARCHAR(255),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_health_services_country_id
    ON health_services(country_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS health_services;
-- +goose StatementEnd
