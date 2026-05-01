-- name: GetCombos :many
SELECT id,
    name,
    price
FROM combos
ORDER BY name ASC;
-- name: GetCombo :one
SELECT id,
    name,
    price
FROM combos
WHERE id = $1;
-- name: CreateCombo :one
INSERT INTO combos (name, price)
VALUES ($1, $2)
RETURNING id,
    name,
    price;
-- name: UpdateCombo :exec
UPDATE combos
SET name = $2,
    price = $3
WHERE id = $1;
-- name: DeleteCombo :exec
DELETE FROM combos
WHERE id = $1;
-- name: GetComboItemsAdmin :many
SELECT
    ci.quantity,
    i.id    AS item_id,
    i.name  AS item_name,
    i.price AS item_price
FROM combo_items ci
    JOIN items i ON ci.item_id = i.id
WHERE ci.combo_id = $1
ORDER BY i.name ASC;
-- name: AddComboItem :exec
INSERT INTO combo_items (combo_id, item_id, quantity)
VALUES ($1, $2, $3)
ON CONFLICT (combo_id, item_id) DO UPDATE SET quantity = EXCLUDED.quantity;
-- name: DeleteComboItem :exec
DELETE FROM combo_items
WHERE combo_id = $1
  AND item_id = $2;
-- name: GetComboSubstitutions :many
SELECT
    sub.original_item_id,
    orig.name AS original_item_name,
    sub.substitute_item_id,
    subst.name AS substitute_item_name,
    sub.price_delta
FROM combo_item_substitutions sub
    JOIN items orig ON sub.original_item_id = orig.id
    JOIN items subst ON sub.substitute_item_id = subst.id
WHERE sub.combo_id = $1
ORDER BY orig.name, subst.name;
-- name: AddComboSubstitution :exec
INSERT INTO combo_item_substitutions (combo_id, original_item_id, substitute_item_id, price_delta)
VALUES ($1, $2, $3, $4)
ON CONFLICT (combo_id, original_item_id, substitute_item_id)
DO UPDATE SET price_delta = EXCLUDED.price_delta;
-- name: DeleteComboSubstitution :exec
DELETE FROM combo_item_substitutions
WHERE combo_id = $1
    AND original_item_id = $2
    AND substitute_item_id = $3;
