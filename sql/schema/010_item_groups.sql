-- +goose Up
-- The old "properties" column holds freeform item groups (weapon MOD rune
-- groups, armor material groups, and curated weapon type groups), not the
-- 5e.tools property list.
ALTER TABLE items RENAME COLUMN properties TO groups;

-- +goose Down
ALTER TABLE items RENAME COLUMN groups TO properties;
