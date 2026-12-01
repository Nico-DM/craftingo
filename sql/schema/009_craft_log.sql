-- +goose Up
-- One row per crafted output produced by finalizing a cart. The recipe and
-- consumed ingredients are snapshots so the log stays readable after the
-- catalog or the inventory changes. inventory_unit_id is NULL when the output
-- was consumed by a later line in the same cart.
CREATE TABLE craft_log (
    id                TEXT PRIMARY KEY,
    owner_id          TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    inventory_unit_id TEXT REFERENCES inventory_units (id) ON DELETE SET NULL,
    item_id           TEXT REFERENCES items (id) ON DELETE SET NULL,
    name              TEXT NOT NULL,
    quantity          INTEGER NOT NULL CHECK (quantity > 0),
    rarity            TEXT NOT NULL,
    trait             TEXT,
    trait_qty         INTEGER NOT NULL DEFAULT 0 CHECK (trait_qty >= 0),
    tier              INTEGER NOT NULL DEFAULT 0 CHECK (tier >= 0),
    magic             INTEGER NOT NULL DEFAULT 0,
    tags              TEXT NOT NULL DEFAULT '[]',
    recipe            TEXT,
    ingredients       TEXT NOT NULL DEFAULT '[]',
    created_at        TEXT NOT NULL
);

CREATE INDEX idx_craft_log_owner ON craft_log (owner_id, created_at);
CREATE INDEX idx_craft_log_unit ON craft_log (inventory_unit_id);
CREATE INDEX idx_craft_log_item ON craft_log (item_id);

-- +goose Down
DROP TABLE craft_log;
