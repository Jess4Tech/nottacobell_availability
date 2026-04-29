-- name: GetUtensils :many
SELECT id,
    name,
    active
FROM utensils
ORDER BY name ASC;
-- name: GetUtensil :one
SELECT id,
    name,
    active
FROM utensils
WHERE id = $1;
-- name: CreateUtensil :one
INSERT INTO utensils (name, active)
VALUES ($1, $2)
RETURNING id,
    name,
    active;
-- name: UpdateUtensil :exec
UPDATE utensils
SET name = $2,
    active = $3
WHERE id = $1;
-- name: DeleteUtensil :exec
DELETE FROM utensils
WHERE id = $1;
