-- name: GetTags :many
SELECT id,
    name
FROM tags
ORDER BY name ASC;
-- name: GetTag :one
SELECT id,
    name
FROM tags
WHERE id = $1;
-- name: CreateTag :one
INSERT INTO tags (name)
VALUES ($1)
RETURNING id,
    name;
-- name: UpdateTag :one
UPDATE tags
SET name = $2
WHERE id = $1
RETURNING id,
    name;
-- name: DeleteTag :exec
DELETE FROM tags
WHERE id = $1;