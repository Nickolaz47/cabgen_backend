-- name: GetSamples :many
SELECT
    sqlc.embed(s),
    u.username,
    c.code AS country_code,
    o.names AS origin_names,
    ss.names AS sample_source_names,
    m.species AS microorganism_species,
    m.variety AS microorganism_variety,
    sq.brand AS sequencer_brand,
    l.name AS laboratory_name,
    hs.name AS health_service_name
FROM samples s
JOIN users u ON s.user_id = u.id
JOIN countries c ON s.country_id = c.id
JOIN origins o ON s.origin_id = o.id
JOIN sample_sources ss ON s.sample_source_id = ss.id
JOIN microorganisms m ON s.microorganism_id = m.id
JOIN sequencers sq ON s.sequencer_id = sq.id
JOIN laboratories l ON s.laboratory_id = l.id
JOIN health_services hs ON s.health_service_id = hs.id
WHERE (sqlc.narg(input)::text IS NULL
OR s.origin_code ILIKE '%' || sqlc.narg(input) || '%')
AND (sqlc.narg(user_id)::uuid IS NULL
OR s.user_id = sqlc.narg(user_id))
ORDER BY s.created_at DESC, s.id ASC
LIMIT sqlc.narg(page_limit)::int
OFFSET COALESCE(sqlc.narg(page_offset)::int, 0);

-- name: CountSamples :one
SELECT COUNT(*) FROM samples s
WHERE (sqlc.narg(input)::text IS NULL
OR s.origin_code ILIKE '%' || sqlc.narg(input) || '%')
AND (sqlc.narg(user_id)::uuid IS NULL
OR s.user_id = sqlc.narg(user_id));

-- name: GetSampleByID :one
SELECT
    sqlc.embed(s),
    u.username,
    c.code AS country_code,
    o.names AS origin_names,
    ss.names AS sample_source_names,
    m.species AS microorganism_species,
    m.variety AS microorganism_variety,
    sq.brand AS sequencer_brand,
    l.name AS laboratory_name,
    hs.name AS health_service_name
FROM samples s
JOIN users u ON s.user_id = u.id
JOIN countries c ON s.country_id = c.id
JOIN origins o ON s.origin_id = o.id
JOIN sample_sources ss ON s.sample_source_id = ss.id
JOIN microorganisms m ON s.microorganism_id = m.id
JOIN sequencers sq ON s.sequencer_id = sq.id
JOIN laboratories l ON s.laboratory_id = l.id
JOIN health_services hs ON s.health_service_id = hs.id
WHERE s.id = $1 LIMIT 1;

-- name: CreateSample :one
INSERT INTO samples (
    id,
    origin_code,
    collection_date,
    run_number,
    run_date,
    city,
    gender,
    date_of_birth,
    in_network,
    fastq1,
    fastq2,
    fasta,
    user_id,
    country_id,
    origin_id,
    sample_source_id,
    microorganism_id,
    sequencer_id,
    laboratory_id,
    health_service_id
) VALUES (
    COALESCE(sqlc.narg(id)::uuid, uuidv7()),
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16,
    $17, $18, $19
)
RETURNING *;

-- name: UpdateSample :one
UPDATE samples
SET
    origin_code = $2,
    collection_date = $3,
    run_number = $4,
    run_date = $5,
    city = $6,
    gender = $7,
    date_of_birth = $8,
    in_network = $9,
    fastq1 = $10,
    fastq2 = $11,
    fasta = $12,
    user_id = $13,
    country_id = $14,
    origin_id = $15,
    sample_source_id = $16,
    microorganism_id = $17,
    sequencer_id = $18,
    laboratory_id = $19,
    health_service_id = $20,

    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteSample :execrows
DELETE FROM samples
WHERE id = $1;
