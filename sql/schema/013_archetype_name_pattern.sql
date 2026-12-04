-- +goose Up
-- Generated modifier combos are normally named "<modifier> <base>". Some, such
-- as barding, put the base first ("Leather Barding"). A name pattern lets the
-- dataset describe that ordering without hard-coding it in the composer.
ALTER TABLE items ADD COLUMN archetype_name_pattern TEXT;

-- +goose Down
ALTER TABLE items DROP COLUMN archetype_name_pattern;
