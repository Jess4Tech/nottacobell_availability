-- Ingredients table
CREATE TABLE IF NOT EXISTS ingredients(
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    active BOOLEAN NOT NULL DEFAULT FALSE
);
-- Containers table
CREATE TABLE IF NOT EXISTS containers(
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    active BOOLEAN NOT NULL DEFAULT FALSE
);
-- Utensils table
CREATE TABLE IF NOT EXISTS utensils(
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    active BOOLEAN NOT NULL DEFAULT FALSE
);
-- Tags for ingredients, such as vegan, vegetarian, dairy, etc.
CREATE TABLE IF NOT EXISTS tags(
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL
);
-- The join table for tags + ingredients
CREATE TABLE IF NOT EXISTS ingredient_tags(
    ingredient_id INT NOT NULL REFERENCES ingredients(id),
    tag_id INT NOT NULL REFERENCES tags(id),
    PRIMARY KEY (ingredient_id, tag_id)
);
-- Items table, for all items created by corporate
CREATE TABLE IF NOT EXISTS items(
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    active BOOLEAN NOT NULL DEFAULT FALSE,
    price INT
);
-- The steps to build an item
CREATE TABLE IF NOT EXISTS item_steps(
    id SERIAL PRIMARY KEY,
    item_id INT NOT NULL REFERENCES items(id),
    step_order INT NOT NULL,
    action_name VARCHAR(16),
    utensil_id INT REFERENCES utensils(id),
    container_id INT REFERENCES containers(id),
    ingredient_id INT REFERENCES ingredients(id),
    quantity INT,
    CONSTRAINT item_step_has_content CHECK (
        action_name IS NOT NULL
        OR utensil_id IS NOT NULL
        OR container_id IS NOT NULL
        OR ingredient_id IS NOT NULL
    )
);
CREATE TABLE IF NOT EXISTS item_ingredient_substitutions(
    item_id INT NOT NULL REFERENCES items(id),
    original_ingredient_id INT NOT NULL REFERENCES ingredients(id),
    substitute_ingredient_id INT NOT NULL REFERENCES ingredients(id),
    price_delta INT NOT NULL,
    PRIMARY KEY (item_id, original_ingredient_id, substitute_ingredient_id)
);
-- Combos made by corporate
CREATE TABLE IF NOT EXISTS combos(
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    price INT NOT NULL
);
-- Items in a combo
CREATE TABLE IF NOT EXISTS combo_items(
    combo_id INT NOT NULL REFERENCES combos(id),
    item_id INT NOT NULL REFERENCES items(id),
    quantity INT NOT NULL,
    PRIMARY KEY (combo_id, item_id)
);
-- Items that an item in a combo can be substituted with
CREATE TABLE IF NOT EXISTS combo_item_substitutions(
    combo_id INT NOT NULL REFERENCES combos(id),
    original_item_id INT NOT NULL REFERENCES items(id),
    substitute_item_id INT NOT NULL REFERENCES items(id),
    price_delta INT NOT NULL,
    PRIMARY KEY (combo_id, original_item_id, substitute_item_id)
);
-- Stores
CREATE TABLE IF NOT EXISTS stores(
    id SERIAL PRIMARY KEY,
    address TEXT NOT NULL
);
-- Items available at a store
CREATE TABLE IF NOT EXISTS store_items(
    store_id INT NOT NULL REFERENCES stores(id),
    item_id INT NOT NULL REFERENCES items(id),
    active BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (store_id, item_id)
);
-- Ingredients available at a store
CREATE TABLE IF NOT EXISTS store_ingredients(
    store_id INT NOT NULL REFERENCES stores(id),
    ingredient_id INT NOT NULL REFERENCES ingredients(id),
    active BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (store_id, ingredient_id)
);
-- Containers available at a store
CREATE TABLE IF NOT EXISTS store_containers(
    store_id INT NOT NULL REFERENCES stores(id),
    container_id INT NOT NULL REFERENCES containers(id),
    active BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (store_id, container_id)
);