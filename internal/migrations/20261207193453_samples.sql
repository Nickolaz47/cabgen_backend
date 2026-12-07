-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS samples (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    origin_code VARCHAR(255) NOT NULL,
    collection_date TIMESTAMPTZ NOT NULL,
    run_number VARCHAR(255) NOT NULL,
    run_date TIMESTAMPTZ NOT NULL,
    city VARCHAR(255) NOT NULL,
    gender VARCHAR(15),
    date_of_birth TIMESTAMPTZ,
    in_network BOOLEAN NOT NULL DEFAULT FALSE,
    fastq1 VARCHAR(255),
    fastq2 VARCHAR(255),
    fasta VARCHAR(255),

    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    country_id BIGINT NOT NULL REFERENCES countries(id),
    origin_id UUID NOT NULL REFERENCES origins(id),
    sample_source_id UUID NOT NULL REFERENCES sample_sources(id),
    microorganism_id UUID NOT NULL REFERENCES microorganisms(id),
    sequencer_id UUID NOT NULL REFERENCES sequencers(id),
    laboratory_id UUID NOT NULL REFERENCES laboratories(id),
    health_service_id UUID NOT NULL REFERENCES health_services(id),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_samples_user_id
    ON samples(user_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS samples;
-- +goose StatementEnd