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
