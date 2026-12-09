-- name: GetAnalyses :many
SELECT
    sqlc.embed(a),
    u.username,
    s.origin_code
FROM analyses a
JOIN users u ON a.user_id = u.id
JOIN samples s ON a.sample_id = s.id
WHERE (sqlc.narg(origin_code)::text IS NULL
OR s.origin_code ILIKE '%' || sqlc.narg(origin_code) || '%')
AND (sqlc.narg(type)::text IS NULL
OR a.type = sqlc.narg(type))
AND (sqlc.narg(user_id)::uuid IS NULL
OR a.user_id = sqlc.narg(user_id))
AND (sqlc.narg(username)::text IS NULL
OR u.username = sqlc.narg(username))
ORDER BY a.created_at DESC, a.id ASC
LIMIT sqlc.narg(page_limit)::int
OFFSET COALESCE(sqlc.narg(page_offset)::int, 0);

-- name: CountAnalyses :one
SELECT COUNT(*) FROM analyses a
JOIN users u ON a.user_id = u.id
JOIN samples s ON a.sample_id = s.id
WHERE (sqlc.narg(origin_code)::text IS NULL
OR s.origin_code ILIKE '%' || sqlc.narg(origin_code) || '%')
AND (sqlc.narg(type)::text IS NULL
OR a.type = sqlc.narg(type))
AND (sqlc.narg(user_id)::uuid IS NULL
OR a.user_id = sqlc.narg(user_id))
AND (sqlc.narg(username)::text IS NULL
OR u.username = sqlc.narg(username));

-- name: GetAnalysisByID :one
SELECT
    sqlc.embed(a),
    sqlc.embed(s),
    u.username,
    u.name AS user_name,
    u.email AS user_email,
    u.language AS user_language
FROM analyses a
JOIN users u ON a.user_id = u.id
JOIN samples s ON a.sample_id = s.id
WHERE a.id = $1 LIMIT 1;

-- name: GetAnalysesByIDs :many
SELECT
    sqlc.embed(a),
    u.username,
    s.origin_code
FROM analyses a
JOIN users u ON a.user_id = u.id
JOIN samples s ON a.sample_id = s.id
WHERE a.id = ANY(sqlc.arg(ids)::uuid[])
AND (sqlc.narg(user_id)::uuid IS NULL
OR a.user_id = sqlc.narg(user_id))
ORDER BY a.created_at DESC, a.id ASC;

-- name: GetDashboardAnalyses :many
SELECT
    sqlc.embed(a),
    sqlc.embed(s),
    ss.names AS sample_source_names
FROM analyses a
JOIN samples s ON s.id = a.sample_id
JOIN sample_sources ss ON ss.id = s.sample_source_id
WHERE a.id IN (
    SELECT DISTINCT ON (a2.sample_id) a2.id
    FROM analyses a2
    JOIN samples s2 ON s2.id = a2.sample_id
    WHERE s2.in_network = true
      AND a2.status = 'DONE'
      AND a2.type IN ('GENOME', 'COMPLETE')
    ORDER BY a2.sample_id, a2.created_at DESC, a2.id DESC
)
AND CAST(NULLIF(a.metrics->>'completeness', '') AS REAL) >= 95
AND CAST(NULLIF(a.metrics->>'contamination', '') AS REAL) <= 5
AND CAST(NULLIF(a.metrics->>'contigs', '') AS REAL) <= 500
ORDER BY a.created_at DESC;

-- name: CountAnalysesBySampleID :one
SELECT COUNT(*) FROM analyses
WHERE sample_id = $1;

-- name: CreateAnalysis :one
INSERT INTO analyses (
    id,
    type,
    status,
    step,
    task_id,
    fastqc1,
    fastqc2,
    metrics,
    results_zip_path,
    error_message,
    started_at,
    finished_at,
    user_id,
    sample_id
) VALUES (
    COALESCE(sqlc.narg(id)::uuid, uuidv7()),
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13
)
RETURNING *;

-- name: UpdateAnalysis :one
UPDATE analyses
SET
    type = $2,
    status = $3,
    step = $4,
    task_id = $5,
    fastqc1 = $6,
    fastqc2 = $7,
    metrics = $8,
    results_zip_path = $9,
    error_message = $10,
    started_at = $11,
    finished_at = $12,
    user_id = $13,
    sample_id = $14,

    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteAnalysis :execrows
DELETE FROM analyses
WHERE id = $1;
