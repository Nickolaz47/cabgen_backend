-- name: GetCountries :many
SELECT * FROM countries
ORDER BY code ASC;

-- name: GetCountriesByName :many
SELECT * FROM countries
WHERE names ->> sqlc.arg(lang)::text ILIKE '%' || sqlc.arg(name)::text || '%'
ORDER BY names ->> sqlc.arg(lang)::text ASC;

-- name: GetCountryByID :one
SELECT * FROM countries
WHERE id = $1 LIMIT 1;

-- name: GetCountryByCode :one
SELECT * FROM countries
WHERE code = $1 LIMIT 1;

-- name: GetCountryDuplicate :one
SELECT * FROM countries c
WHERE c.code IS DISTINCT FROM sqlc.narg(exclude_code)::char(3)
AND EXISTS (
    SELECT 1
    FROM jsonb_each_text(sqlc.arg(names)::jsonb) AS n(lang, value)
    WHERE LOWER(c.names ->> n.lang) = LOWER(n.value)
)
LIMIT 1;

-- name: CountCountries :one
SELECT COUNT(*) FROM countries;

-- name: CreateCountry :one
INSERT INTO countries (
    code,
    names
) VALUES (
    $1, $2
)
RETURNING *;

-- name: UpdateCountry :one
UPDATE countries
SET
    code = $2,
    names = $3,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteCountry :execrows
DELETE FROM countries
WHERE id = $1;