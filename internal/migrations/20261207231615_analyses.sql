-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS analyses (
    id UUID PRIMARY KEY DEFAULT uuidv7(),

    type VARCHAR(20) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    step VARCHAR(20) NOT NULL DEFAULT '',
    task_id VARCHAR(255),

    fastqc1 VARCHAR(255),
    fastqc2 VARCHAR(255),

    metrics JSONB NOT NULL DEFAULT '{}'::jsonb,
    results_zip_path VARCHAR(255),

    error_message TEXT,
    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,

    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    sample_id UUID NOT NULL REFERENCES samples(id) ON DELETE CASCADE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_analyses_user_id
    ON analyses(user_id);
CREATE INDEX IF NOT EXISTS idx_analyses_sample_id
    ON analyses(sample_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS analyses;
-- +goose StatementEnd
