-- name: CreateObservationWithSerial :one
WITH incremented AS (
    INSERT INTO serial_counters (prefix, year, counter)
    VALUES (
        @prefix,
        EXTRACT(YEAR FROM NOW())::int,
        1
    )
    ON CONFLICT (prefix, year)
    DO UPDATE SET counter = serial_counters.counter + 1
    RETURNING prefix, year, counter
)
INSERT INTO observations (
    prefix,
    year,
    sequence,
    observation_date,
    location,
    observer_name,
    observer_position,
    description,
    corrective_actions,
    responsible,
    closing_date,
    corrective_action_status,
    hse_observation_type,
    status,
    categories,
    additional_comments,
    submitted_by,
    submitted_at
)
SELECT
    incremented.prefix,
    incremented.year,
    incremented.counter,
    @observation_date,
    @location,
    @observer_name,
    @observer_position,
    @description,
    @corrective_actions,
    @responsible,
    @closing_date,
    @corrective_action_status,
    @hse_observation_type,
    @status,
    @categories,
    @additional_comments,
    @submitted_by,
    NOW()
FROM incremented
RETURNING *;


-- name: GetAllObservationsPaginated :many
SELECT * FROM observations
ORDER BY submitted_at DESC
LIMIT $1 OFFSET $2;


-- name: CountObservations :one
SELECT COUNT(*) FROM observations;


-- name: GetObservationBySerial :one
SELECT * FROM observations
WHERE serial_number = $1
LIMIT 1;


-- name: GetObservationByID :one
SELECT * FROM observations
WHERE id = $1
LIMIT 1;


-- name: UpdateObservationStatus :execrows
UPDATE observations
SET status = $1,
    corrective_action_status = $2,
    closing_date = $3
WHERE serial_number = $4;


-- name: GetObservationsByStatus :many
SELECT * FROM observations
WHERE status = $1
ORDER BY submitted_at DESC
LIMIT $2 OFFSET $3;


-- name: CountObservationsByStatus :one
SELECT COUNT(*) FROM observations
WHERE status = $1;


-- name: GetObservationsByHSEType :many
SELECT * FROM observations
WHERE hse_observation_type = $1
ORDER BY submitted_at DESC
LIMIT $2 OFFSET $3;


-- name: CountObservationsByHSEType :one
SELECT COUNT(*) FROM observations
WHERE hse_observation_type = $1;