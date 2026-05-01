-- name: GetActiveStoreItems :many
SELECT i.id,
    i.name,
    i.price
FROM items i
    JOIN store_items si ON i.id = si.item_id
WHERE si.store_id = $1
    AND si.active = true
    AND i.active = true;
-- name: GetItemRecipe :many
SELECT s.step_order,
    s.action_name,
    s.quantity,
    i.id AS ingredient_id,
    i.name AS ingredient_name,
    c.id AS container_id,
    c.name AS container_name,
    u.id AS utensil_id,
    u.name AS utensil_name
FROM item_steps s
    LEFT JOIN ingredients i ON s.ingredient_id = i.id
    LEFT JOIN containers c ON s.container_id = c.id
    LEFT JOIN utensils u ON s.utensil_id = u.id
WHERE s.item_id = $1
ORDER BY s.step_order ASC;
-- name: GetAvailableIngredientSubstitutions :many
SELECT sub.original_ingredient_id,
    orig.name AS original_ingredient_name,
    sub.substitute_ingredient_id,
    subst.name AS substitute_ingredient_name,
    sub.price_delta
FROM item_ingredient_substitutions sub
    JOIN ingredients orig ON sub.original_ingredient_id = orig.id
    JOIN ingredients subst ON sub.substitute_ingredient_id = subst.id
    JOIN store_ingredients si ON subst.id = si.ingredient_id
WHERE sub.item_id = $1
    AND si.store_id = $2
    AND si.active = true
    AND subst.active = true;
-- name: GetComboItems :many
SELECT ci.item_id,
    i.name,
    ci.quantity
FROM combo_items ci
    JOIN items i ON ci.item_id = i.id
WHERE ci.combo_id = $1;
-- name: GetComboItemSubstitutions :many
SELECT sub.original_item_id,
    orig.name AS original_item_name,
    sub.substitute_item_id,
    subst.name AS substitute_item_name,
    sub.price_delta
FROM combo_item_substitutions sub
    JOIN items orig ON sub.original_item_id = orig.id
    JOIN items subst ON sub.substitute_item_id = subst.id
WHERE sub.combo_id = $1;
-- name: CheckMissingItemIngredients :many
SELECT s.ingredient_id,
    i.name
FROM item_steps s
    JOIN ingredients i ON s.ingredient_id = i.id
    LEFT JOIN store_ingredients si ON i.id = si.ingredient_id
    AND si.store_id = $2
WHERE s.item_id = $1
    AND s.ingredient_id IS NOT NULL
    AND (
        si.active IS FALSE
        OR si.active IS NULL
        OR i.active IS FALSE
    );