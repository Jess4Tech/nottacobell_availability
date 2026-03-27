-- name: GetIngredients :many
SELECT i.id,
    i.name,
    i.active,
    COALESCE(
        ARRAY_AGG(t.id) FILTER (
            WHERE t.id IS NOT NULL
        ),
        '{}'
    )::int [] AS tag_ids,
    COALESCE(
        ARRAY_AGG(t.name) FILTER (
            WHERE t.name IS NOT NULL
        ),
        '{}'
    )::text [] AS tag_names
FROM ingredients i
    LEFT JOIN ingredient_tags it ON i.id = it.ingredient_id
    LEFT JOIN tags t ON it.tag_id = t.id
GROUP BY i.id
ORDER BY i.name ASC;
-- name: GetIngredient :one
SELECT i.id,
    i.name,
    i.active,
    COALESCE(
        ARRAY_AGG(t.id) FILTER (
            WHERE t.id IS NOT NULL
        ),
        '{}'
    )::int [] AS tag_ids,
    COALESCE(
        ARRAY_AGG(t.name) FILTER (
            WHERE t.name IS NOT NULL
        ),
        '{}'
    )::text [] AS tag_names
FROM ingredients i
    LEFT JOIN ingredient_tags it ON i.id = it.ingredient_id
    LEFT JOIN tags t ON it.tag_id = t.id
WHERE i.id = $1
GROUP BY i.id;
-- name: CreateIngredient :one
INSERT INTO ingredients (name, active)
VALUES ($1, $2)
RETURNING id;
-- name: UpdateIngredient :exec
UPDATE ingredients
SET name = $2,
    active = $3
WHERE id = $1;
-- name: DeleteIngredient :exec
DELETE FROM ingredients
WHERE id = $1;
-- name: ClearIngredientTags :exec
DELETE FROM ingredient_tags
WHERE ingredient_id = $1;
-- name: AddIngredientTag :exec
INSERT INTO ingredient_tags (ingredient_id, tag_id)
VALUES ($1, $2) ON CONFLICT DO NOTHING;