-- name: GetStores :many
SELECT id,
    address
FROM stores
ORDER BY address ASC;
-- name: GetStore :one
SELECT id,
    address
FROM stores
WHERE id = $1;
-- name: CreateStore :one
INSERT INTO stores (address)
VALUES ($1)
RETURNING id,
    address;
-- name: UpdateStore :exec
UPDATE stores
SET address = $2
WHERE id = $1;
-- name: DeleteStore :exec
DELETE FROM stores
WHERE id = $1;
-- name: GetStoreItemAvailability :many
SELECT i.id AS item_id,
    i.name AS item_name,
    i.price,
    COALESCE(si.active, false) AS available
FROM items i
    LEFT JOIN store_items si ON i.id = si.item_id
    AND si.store_id = $1
WHERE i.active = true
ORDER BY i.name ASC;
-- name: SetStoreItemAvailability :exec
INSERT INTO store_items (store_id, item_id, active)
VALUES ($1, $2, $3) ON CONFLICT (store_id, item_id) DO
UPDATE
SET active = EXCLUDED.active;
