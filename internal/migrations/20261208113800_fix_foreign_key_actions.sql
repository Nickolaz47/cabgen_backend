-- +goose Up
-- +goose StatementBegin
DO $$
DECLARE
    fk RECORD;
    con RECORD;
BEGIN
    FOR fk IN
        SELECT * FROM (VALUES
            ('analyses', 'sample_id', 'samples', 'CASCADE'),
            ('analyses', 'user_id', 'users', 'CASCADE'),
            ('samples', 'user_id', 'users', 'CASCADE'),
            ('tickets', 'admin_id', 'users', 'SET NULL'),
            ('audits', 'user_id', 'users', 'SET NULL')
        ) AS t(tbl, col, ref_tbl, action)
    LOOP
        FOR con IN
            SELECT c.conname
            FROM pg_constraint c
            JOIN pg_class r ON r.oid = c.conrelid
            JOIN pg_namespace n ON n.oid = r.relnamespace
            JOIN pg_attribute a ON a.attrelid = c.conrelid
                AND a.attnum = ANY (c.conkey)
            WHERE c.contype = 'f'
              AND n.nspname = current_schema()
              AND r.relname = fk.tbl
              AND a.attname = fk.col
        LOOP
            EXECUTE format('ALTER TABLE %I DROP CONSTRAINT %I',
                fk.tbl, con.conname);
        END LOOP;

        EXECUTE format(
            'ALTER TABLE %I ADD CONSTRAINT %I FOREIGN KEY (%I) '
            'REFERENCES %I(id) ON DELETE %s',
            fk.tbl, 'fk_' || fk.tbl || '_' || fk.col, fk.col,
            fk.ref_tbl, fk.action);
    END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 1;
-- +goose StatementEnd
