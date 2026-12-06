-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS audit (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    event VARCHAR(50) NOT NULL,
    source VARCHAR(50) NOT NULL,
    status INT NOT NULL,
    metadata JSONB DEFAULT '{}'::jsonb,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_audit_user_id
    ON audit(user_id);

CREATE INDEX IF NOT EXISTS idx_audit_event_created
    ON audit(event, created_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS audit;
-- +goose StatementEnd
