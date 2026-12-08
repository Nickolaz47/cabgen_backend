-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = current_schema()
          AND table_name = 'analyses'
          AND column_name = 'fast_qc1'
    ) AND NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = current_schema()
          AND table_name = 'analyses'
          AND column_name = 'fastqc1'
    ) THEN
        ALTER TABLE analyses RENAME COLUMN fast_qc1 TO fastqc1;
    END IF;

    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = current_schema()
          AND table_name = 'analyses'
          AND column_name = 'fast_qc2'
    ) AND NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = current_schema()
          AND table_name = 'analyses'
          AND column_name = 'fastqc2'
    ) THEN
        ALTER TABLE analyses RENAME COLUMN fast_qc2 TO fastqc2;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = current_schema()
          AND table_name = 'analyses'
          AND column_name = 'fastqc1'
    ) AND NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = current_schema()
          AND table_name = 'analyses'
          AND column_name = 'fast_qc1'
    ) THEN
        ALTER TABLE analyses RENAME COLUMN fastqc1 TO fast_qc1;
    END IF;

    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = current_schema()
          AND table_name = 'analyses'
          AND column_name = 'fastqc2'
    ) AND NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = current_schema()
          AND table_name = 'analyses'
          AND column_name = 'fast_qc2'
    ) THEN
        ALTER TABLE analyses RENAME COLUMN fastqc2 TO fast_qc2;
    END IF;
END $$;
-- +goose StatementEnd
