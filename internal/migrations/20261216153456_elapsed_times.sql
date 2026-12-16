-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS elapsed_times (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    step VARCHAR(30) NOT NULL,
    duration BIGINT NOT NULL,

    analysis_id UUID REFERENCES analyses(id) ON DELETE SET NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_elapsed_times_step ON elapsed_times(step);
CREATE INDEX IF NOT EXISTS idx_elapsed_times_analysis_id ON elapsed_times(analysis_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS elapsed_times;
-- +goose StatementEnd
