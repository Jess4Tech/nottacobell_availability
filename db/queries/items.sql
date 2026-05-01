-- name: GetItems :many
SELECT id,
    name,
    active,
    price
FROM items
ORDER BY name ASC;
-- name: GetItem :one
SELECT id,
    name,
    active,
    price
FROM items
WHERE id = $1;
-- name: CreateItem :one
INSERT INTO items (name, active, price)
VALUES ($1, $2, $3)
RETURNING id,
    name,
    active,
    price;
-- name: UpdateItem :exec
UPDATE items
SET name = $2,
    active = $3,
    price = $4
WHERE id = $1;
-- name: DeleteItem :exec
DELETE FROM items
WHERE id = $1;
-- name: GetItemSteps :many
SELECT
    s.id,
    s.step_order,
    s.action_name,
    s.quantity,
    i.id   AS ingredient_id,
    i.name AS ingredient_name,
    u.id   AS utensil_id,
    u.name AS utensil_name
FROM item_steps s
    LEFT JOIN ingredients i ON s.ingredient_id = i.id
    LEFT JOIN utensils u ON s.utensil_id = u.id
WHERE s.item_id = $1
ORDER BY s.step_order ASC;
-- name: AddItemIngredientStep :one
INSERT INTO item_steps (item_id, step_order, ingredient_id, quantity, utensil_id)
VALUES (
    $1,
    COALESCE((SELECT MAX(step_order) FROM item_steps WHERE item_id = $1), 0) + 1,
    $2,
    $3,
    $4
)
RETURNING id, step_order;
-- name: AddItemUtensilStep :one
INSERT INTO item_steps (item_id, step_order, utensil_id)
VALUES (
    $1,
    COALESCE((SELECT MAX(step_order) FROM item_steps WHERE item_id = $1), 0) + 1,
    $2
)
RETURNING id, step_order;
-- name: AddItemActionStep :one
INSERT INTO item_steps (item_id, step_order, action_name)
VALUES (
    $1,
    COALESCE((SELECT MAX(step_order) FROM item_steps WHERE item_id = $1), 0) + 1,
    $2
)
RETURNING id, step_order;
-- name: UpdateItemStepQuantity :exec
UPDATE item_steps
SET quantity = $2
WHERE id = $1;
-- name: DeleteItemStep :exec
DELETE FROM item_steps
WHERE id = $1;
-- name: GetItemSubstitutions :many
SELECT
    sub.original_ingredient_id,
    orig.name AS original_ingredient_name,
    sub.substitute_ingredient_id,
    subst.name AS substitute_ingredient_name,
    sub.price_delta
FROM item_ingredient_substitutions sub
    JOIN ingredients orig ON sub.original_ingredient_id = orig.id
    JOIN ingredients subst ON sub.substitute_ingredient_id = subst.id
WHERE sub.item_id = $1
ORDER BY orig.name, subst.name;
-- name: AddItemSubstitution :exec
INSERT INTO item_ingredient_substitutions (item_id, original_ingredient_id, substitute_ingredient_id, price_delta)
VALUES ($1, $2, $3, $4)
ON CONFLICT (item_id, original_ingredient_id, substitute_ingredient_id)
DO UPDATE SET price_delta = EXCLUDED.price_delta;
-- name: DeleteItemSubstitution :exec
DELETE FROM item_ingredient_substitutions
WHERE item_id = $1
    AND original_ingredient_id = $2
    AND substitute_ingredient_id = $3;
