-- name: GetElapsedTimes :many
SELECT * FROM elapsed_times
ORDER BY created_at DESC;

-- name: GetElapsedTimesByStep :many
SELECT * FROM elapsed_times
WHERE step = $1
ORDER BY created_at DESC;

-- name: GetElapsedTimesByAnalysisID :many
SELECT * FROM elapsed_times
WHERE analysis_id = $1 
ORDER BY created_at DESC;

-- name: GetElapsedTimeByID :one
SELECT * FROM elapsed_times
WHERE id = $1 LIMIT 1;

-- name: GetTotalElapsedTimeByAnalysisID :one
SELECT COALESCE(SUM(e.duration), 0)::bigint AS total_duration
FROM elapsed_times e
WHERE e.analysis_id = $1;

-- name: GetElapsedTimeStatsByStep :many
SELECT
    e.step,
    COUNT(*)::bigint AS total_runs,
    AVG(e.duration)::float8 AS avg_duration,
    MIN(e.duration)::bigint AS min_duration,
    MAX(e.duration)::bigint AS max_duration,
    PERCENTILE_CONT(0.50) WITHIN GROUP (ORDER BY e.duration)::float8 AS p50_duration,
    PERCENTILE_CONT(0.95) WITHIN GROUP (ORDER BY e.duration)::float8 AS p95_duration,
    PERCENTILE_CONT(0.99) WITHIN GROUP (ORDER BY e.duration)::float8 AS p99_duration
FROM elapsed_times e
WHERE (sqlc.narg(step)::text IS NULL OR e.step = sqlc.narg(step))
GROUP BY e.step
ORDER BY p95_duration DESC;

-- name: CreateElapsedTime :one
INSERT INTO elapsed_times (
    step,
    duration,
    analysis_id
) VALUES (
    $1, $2, $3
)
RETURNING *;

-- name: UpdateElapsedTime :one
UPDATE elapsed_times
SET
    step = $2,
    duration = $3,
    analysis_id = $4,

    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteElapsedTime :execrows
DELETE FROM elapsed_times
WHERE id = $1;