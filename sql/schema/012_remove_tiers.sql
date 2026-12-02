-- +goose Up
-- Remove +N gear tiers. The catalog no longer has tier templates or tiered
-- ingredients, so the tier columns, the template flag and the inherit recipe
-- kind are gone.
--
-- SQLite cannot drop a column referenced by a CHECK constraint, so the affected
-- tables are rebuilt. Every rebuilt table points at the other `_new` tables,
-- and the old tables are dropped leaf-first. That matters: dropping a parent
-- while foreign keys are enabled runs an implicit DELETE, which would cascade
-- into the recipe tree and null out inventory/craft-log item links.

-- Existing databases still contain the old tier rows even though the dataset
-- no longer emits them. Delete them (and their inherit recipes) before copying
-- so the new constraints hold and no stale +N item survives. Inventory and
-- craft-log rows keep their name/rarity snapshot; only the catalog link goes.
--
-- Vicious Weapon was also flagged is_template in the old data, but it is a
-- named modifier and must stay. The name/category test only matches +N gear.
DELETE FROM recipe_extras
WHERE recipe_id IN (
    SELECT r.id FROM recipes r JOIN items i ON i.id = r.item_id
    WHERE r.kind = 'inherit'
       OR i.archetype_kind = 'tier'
       OR (i.category IN ('Weapon', 'Armor', 'Ammunition', 'Shield')
           AND (i.name LIKE '%+1%' OR i.name LIKE '%+2%'
                OR i.name LIKE '%+3%' OR i.name LIKE '%+4%'
                OR i.name LIKE '%+5%'))
);

DELETE FROM recipe_options
WHERE group_id IN (
    SELECT g.id FROM recipe_groups g
    JOIN recipes r ON r.id = g.recipe_id
    JOIN items i ON i.id = r.item_id
    WHERE r.kind = 'inherit'
       OR i.archetype_kind = 'tier'
       OR (i.category IN ('Weapon', 'Armor', 'Ammunition', 'Shield')
           AND (i.name LIKE '%+1%' OR i.name LIKE '%+2%'
                OR i.name LIKE '%+3%' OR i.name LIKE '%+4%'
                OR i.name LIKE '%+5%'))
);

DELETE FROM recipe_groups
WHERE recipe_id IN (
    SELECT r.id FROM recipes r JOIN items i ON i.id = r.item_id
    WHERE r.kind = 'inherit'
       OR i.archetype_kind = 'tier'
       OR (i.category IN ('Weapon', 'Armor', 'Ammunition', 'Shield')
           AND (i.name LIKE '%+1%' OR i.name LIKE '%+2%'
                OR i.name LIKE '%+3%' OR i.name LIKE '%+4%'
                OR i.name LIKE '%+5%'))
);

DELETE FROM recipes
WHERE kind = 'inherit'
   OR item_id IN (
        SELECT id FROM items
        WHERE archetype_kind = 'tier'
           OR (category IN ('Weapon', 'Armor', 'Ammunition', 'Shield')
               AND (name LIKE '%+1%' OR name LIKE '%+2%'
                    OR name LIKE '%+3%' OR name LIKE '%+4%'
                    OR name LIKE '%+5%'))
   );

UPDATE inventory_units
SET item_id = NULL
WHERE item_id IN (
    SELECT id FROM items
    WHERE archetype_kind = 'tier'
       OR (category IN ('Weapon', 'Armor', 'Ammunition', 'Shield')
           AND (name LIKE '%+1%' OR name LIKE '%+2%'
                OR name LIKE '%+3%' OR name LIKE '%+4%'
                OR name LIKE '%+5%'))
);

UPDATE craft_log
SET item_id = NULL
WHERE item_id IN (
    SELECT id FROM items
    WHERE archetype_kind = 'tier'
       OR (category IN ('Weapon', 'Armor', 'Ammunition', 'Shield')
           AND (name LIKE '%+1%' OR name LIKE '%+2%'
                OR name LIKE '%+3%' OR name LIKE '%+4%'
                OR name LIKE '%+5%'))
);

DELETE FROM items
WHERE archetype_kind = 'tier'
   OR (category IN ('Weapon', 'Armor', 'Ammunition', 'Shield')
       AND (name LIKE '%+1%' OR name LIKE '%+2%'
            OR name LIKE '%+3%' OR name LIKE '%+4%'
            OR name LIKE '%+5%'));

CREATE TABLE items_new (
    id                TEXT PRIMARY KEY,
    name              TEXT NOT NULL UNIQUE,
    category          TEXT NOT NULL,
    subtype           TEXT,
    type_raw          TEXT NOT NULL,
    rarity            TEXT NOT NULL,
    magic             INTEGER NOT NULL DEFAULT 0 CHECK (magic IN (0, 1)),
    visible           INTEGER NOT NULL DEFAULT 0 CHECK (visible IN (0, 1)),
    source            TEXT NOT NULL,
    short_description TEXT,
    variant_of        TEXT,
    variant_label     TEXT,
    attunement        TEXT,
    damage            TEXT,
    groups            TEXT,
    weight            TEXT,
    value             TEXT,
    description       TEXT,
    scraped_name      TEXT,
    stat_source_code  TEXT,
    stat_source       TEXT,
    match_status      TEXT NOT NULL DEFAULT 'unmatched'
                      CHECK (match_status IN ('matched', 'unmatched', 'needs_review')),
    match_method      TEXT,
    match_detail      TEXT,
    match_confidence  REAL,
    intrinsic_tags       TEXT NOT NULL DEFAULT '[]',
    archetype_kind       TEXT CHECK (archetype_kind IN ('modifier')),
    archetype_base_kind  TEXT CHECK (archetype_base_kind IN ('category', 'item')),
    archetype_base_name  TEXT,
    created_at        TEXT NOT NULL,
    updated_at        TEXT NOT NULL
);

CREATE TABLE recipes_new (
    id              INTEGER PRIMARY KEY,
    item_id         TEXT NOT NULL REFERENCES items_new (id) ON DELETE CASCADE,
    position        INTEGER NOT NULL DEFAULT 1,
    kind            TEXT NOT NULL CHECK (kind IN ('groups')),
    rarity          TEXT NOT NULL,
    output_quantity INTEGER NOT NULL DEFAULT 1,
    notes           TEXT NOT NULL DEFAULT '[]',
    UNIQUE (item_id, position)
);

CREATE TABLE recipe_groups_new (
    id           INTEGER PRIMARY KEY,
    recipe_id    INTEGER NOT NULL REFERENCES recipes_new (id) ON DELETE CASCADE,
    position     INTEGER NOT NULL,
    quantity     INTEGER NOT NULL CHECK (quantity > 0),
    quantity_max INTEGER,
    min_rarity   TEXT,
    trait_mode   TEXT NOT NULL DEFAULT 'fixed' CHECK (trait_mode IN ('fixed', 'variable')),
    trait_var    INTEGER,
    UNIQUE (recipe_id, position)
);

CREATE TABLE recipe_options_new (
    id              INTEGER PRIMARY KEY,
    group_id        INTEGER NOT NULL REFERENCES recipe_groups_new (id) ON DELETE CASCADE,
    position        INTEGER NOT NULL,
    any_raw         INTEGER NOT NULL DEFAULT 0 CHECK (any_raw IN (0, 1)),
    forms           TEXT NOT NULL DEFAULT '[]',
    traits          TEXT NOT NULL DEFAULT '[]',
    tags_all        TEXT NOT NULL DEFAULT '[]',
    tags_any        TEXT NOT NULL DEFAULT '[]',
    output_tags     TEXT NOT NULL DEFAULT '[]',
    output_tags_any TEXT NOT NULL DEFAULT '[]',
    groups_all      TEXT NOT NULL DEFAULT '[]',
    UNIQUE (group_id, position)
);

CREATE TABLE recipe_extras_new (
    id         INTEGER PRIMARY KEY,
    recipe_id  INTEGER NOT NULL REFERENCES recipes_new (id) ON DELETE CASCADE,
    position   INTEGER NOT NULL,
    kind       TEXT NOT NULL CHECK (kind IN ('currency', 'spell', 'narrative')),
    quantity   INTEGER,
    raw        TEXT NOT NULL
);

CREATE TABLE inventory_units_new (
    id         TEXT PRIMARY KEY,
    owner_id   TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind       TEXT NOT NULL CHECK (kind IN ('material', 'crafted')),
    form_kind  TEXT NOT NULL CHECK (form_kind IN ('raw', 'item')),
    form_name  TEXT NOT NULL,
    item_id    TEXT REFERENCES items_new (id) ON DELETE SET NULL,
    name       TEXT NOT NULL,
    rarity     TEXT NOT NULL,
    trait      TEXT,
    trait_qty  INTEGER NOT NULL DEFAULT 0 CHECK (trait_qty >= 0),
    magic      INTEGER NOT NULL DEFAULT 0,
    tags       TEXT NOT NULL DEFAULT '[]',
    quantity   INTEGER NOT NULL DEFAULT 1 CHECK (quantity > 0),
    note       TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE craft_log_new (
    id                TEXT PRIMARY KEY,
    owner_id          TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    inventory_unit_id TEXT REFERENCES inventory_units_new (id) ON DELETE SET NULL,
    item_id           TEXT REFERENCES items_new (id) ON DELETE SET NULL,
    name              TEXT NOT NULL,
    quantity          INTEGER NOT NULL CHECK (quantity > 0),
    rarity            TEXT NOT NULL,
    trait             TEXT,
    trait_qty         INTEGER NOT NULL DEFAULT 0 CHECK (trait_qty >= 0),
    magic             INTEGER NOT NULL DEFAULT 0,
    tags              TEXT NOT NULL DEFAULT '[]',
    recipe            TEXT,
    ingredients       TEXT NOT NULL DEFAULT '[]',
    created_at        TEXT NOT NULL
);

INSERT INTO items_new (
    id, name, category, subtype, type_raw, rarity, magic, visible, source,
    short_description, variant_of, variant_label, attunement, damage, groups,
    weight, value, description, scraped_name, stat_source_code, stat_source,
    match_status, match_method, match_detail, match_confidence, intrinsic_tags,
    archetype_kind, archetype_base_kind, archetype_base_name, created_at, updated_at
)
SELECT
    id, name, category, subtype, type_raw, rarity, magic, visible, source,
    short_description, variant_of, variant_label, attunement, damage, groups,
    weight, value, description, scraped_name, stat_source_code, stat_source,
    match_status, match_method, match_detail, match_confidence, intrinsic_tags,
    archetype_kind, archetype_base_kind, archetype_base_name, created_at, updated_at
FROM items;

INSERT INTO recipes_new (id, item_id, position, kind, rarity, output_quantity, notes)
SELECT id, item_id, position, kind, rarity, output_quantity, notes
FROM recipes;

INSERT INTO recipe_groups_new (
    id, recipe_id, position, quantity, quantity_max, min_rarity, trait_mode, trait_var
)
SELECT id, recipe_id, position, quantity, quantity_max, min_rarity, trait_mode, trait_var
FROM recipe_groups;

INSERT INTO recipe_options_new (
    id, group_id, position, any_raw, forms, traits, tags_all, tags_any,
    output_tags, output_tags_any, groups_all
)
SELECT
    id, group_id, position, any_raw, forms, traits, tags_all, tags_any,
    output_tags, output_tags_any, groups_all
FROM recipe_options;

INSERT INTO recipe_extras_new (id, recipe_id, position, kind, quantity, raw)
SELECT id, recipe_id, position, kind, quantity, raw
FROM recipe_extras;

INSERT INTO inventory_units_new (
    id, owner_id, kind, form_kind, form_name, item_id, name, rarity, trait,
    trait_qty, magic, tags, quantity, note, created_at, updated_at
)
SELECT
    id, owner_id, kind, form_kind, form_name, item_id, name, rarity, trait,
    trait_qty, magic, tags, quantity, note, created_at, updated_at
FROM inventory_units;

INSERT INTO craft_log_new (
    id, owner_id, inventory_unit_id, item_id, name, quantity, rarity, trait,
    trait_qty, magic, tags, recipe, ingredients, created_at
)
SELECT
    id, owner_id, inventory_unit_id, item_id, name, quantity, rarity, trait,
    trait_qty, magic, tags, recipe, ingredients, created_at
FROM craft_log;

-- Leaf-first so no old table is still referenced when it is dropped.
DROP TABLE recipe_options;
DROP TABLE recipe_extras;
DROP TABLE recipe_groups;
DROP TABLE recipes;
DROP TABLE craft_log;
DROP TABLE inventory_units;
DROP TABLE items;

-- Root-first so each rename rewrites the foreign keys in the tables below it.
ALTER TABLE items_new RENAME TO items;
ALTER TABLE recipes_new RENAME TO recipes;
ALTER TABLE recipe_groups_new RENAME TO recipe_groups;
ALTER TABLE recipe_options_new RENAME TO recipe_options;
ALTER TABLE recipe_extras_new RENAME TO recipe_extras;
ALTER TABLE inventory_units_new RENAME TO inventory_units;
ALTER TABLE craft_log_new RENAME TO craft_log;

CREATE INDEX idx_items_category  ON items (category);
CREATE INDEX idx_items_rarity    ON items (rarity);
CREATE INDEX idx_items_source    ON items (source);
CREATE INDEX idx_items_variant   ON items (variant_of);
CREATE INDEX idx_items_match     ON items (match_status);
CREATE INDEX idx_items_archetype ON items (archetype_kind);

CREATE INDEX idx_recipes_item ON recipes (item_id);

CREATE INDEX idx_groups_recipe ON recipe_groups (recipe_id);

CREATE INDEX idx_options_group ON recipe_options (group_id);

CREATE INDEX idx_extras_recipe ON recipe_extras (recipe_id);

CREATE INDEX idx_inventory_owner ON inventory_units (owner_id);
CREATE INDEX idx_inventory_item  ON inventory_units (item_id);
CREATE INDEX idx_inventory_form  ON inventory_units (form_kind, form_name);

CREATE INDEX idx_craft_log_owner ON craft_log (owner_id, created_at);
CREATE INDEX idx_craft_log_unit  ON craft_log (inventory_unit_id);
CREATE INDEX idx_craft_log_item  ON craft_log (item_id);

-- +goose Down
-- Re-add the removed columns. SQLite cannot restore the old CHECK constraint
-- on items.archetype_kind or recipes.kind without another table rebuild.
ALTER TABLE recipe_options ADD COLUMN tier INTEGER;
ALTER TABLE items ADD COLUMN archetype_tier INTEGER;
ALTER TABLE items ADD COLUMN is_template INTEGER NOT NULL DEFAULT 0 CHECK (is_template IN (0, 1));
ALTER TABLE inventory_units ADD COLUMN tier INTEGER NOT NULL DEFAULT 0 CHECK (tier >= 0);
ALTER TABLE craft_log ADD COLUMN tier INTEGER NOT NULL DEFAULT 0 CHECK (tier >= 0);
ALTER TABLE recipes ADD COLUMN base_kind TEXT CHECK (base_kind IN ('category', 'item'));
ALTER TABLE recipes ADD COLUMN base_name TEXT;
