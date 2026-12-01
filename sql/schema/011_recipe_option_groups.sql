-- +goose Up
-- A recipe option can require item groups ("[Hard] Armor", "[Sword] Weapon").
-- Groups are item metadata, distinct from freeform material tags.
ALTER TABLE recipe_options ADD COLUMN groups_all TEXT NOT NULL DEFAULT '[]';

-- +goose Down
ALTER TABLE recipe_options DROP COLUMN groups_all;
