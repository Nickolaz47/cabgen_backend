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
SELECT analysis_id,
       COALESCE(SUM(duration), 0)::bigint AS total_duration
FROM elapsed_times
GROUP BY analysis_id;

-- name: GetAverageElapsedTimeByStep :many
SELECT step, AVG(duration)::float8 as avg_duration 
FROM elapsed_times
GROUP BY step
ORDER BY avg_duration ASC;

-- name: CreateElapsedTime :one
INSERT INTO elapsed_times (
    step,
    duration,
    analysis_id
) VALUES (
    $1, $2, $3
)
RETURNING *;

-- name: UpdateElapsedTimes :one
UPDATE elapsed_times
SET
    step = $2,
    duration = $3,
    analysis_id = $4,

    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteElapsedTimes :execrows
DELETE FROM elapsed_times
WHERE id = $1;