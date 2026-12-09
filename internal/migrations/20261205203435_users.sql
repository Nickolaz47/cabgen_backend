-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    name VARCHAR(255) NOT NULL,
    username VARCHAR(255) NOT NULL UNIQUE,
    email VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    country_id BIGINT NOT NULL REFERENCES countries(id),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    is_part_of_network BOOLEAN NOT NULL DEFAULT FALSE,
    user_role VARCHAR(20) NOT NULL,
    language CHAR(2) NOT NULL DEFAULT 'en',
    interest VARCHAR(255),
    role VARCHAR(255),
    institution VARCHAR(255),
    created_by VARCHAR(255) NOT NULL,
    activated_by VARCHAR(255),
    activated_on TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_users_country_id
    ON users(country_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS users;
-- +goose StatementEnd