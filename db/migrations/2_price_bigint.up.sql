-- I don't know why pq requires this, but here we are.
ALTER TABLE items ALTER COLUMN price TYPE BIGINT USING price::bigint;
ALTER TABLE combos ALTER COLUMN price TYPE BIGINT USING price::bigint;
