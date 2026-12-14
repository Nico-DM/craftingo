-- +goose Up
-- A DM owns exactly one campaign. Players belong to one campaign at a time, and
-- inventory is owned by the campaign instead of the user. There is no safe way
-- to infer which DM a legacy private inventory belonged to, so the existing
-- inventory and craft history are reset by this migration.
CREATE TABLE campaigns (
    id         TEXT PRIMARY KEY,
    dm_id      TEXT NOT NULL UNIQUE REFERENCES users (id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

ALTER TABLE users ADD COLUMN campaign_id TEXT REFERENCES campaigns (id) ON DELETE SET NULL;
CREATE INDEX idx_users_campaign ON users (campaign_id);

-- Every existing DM gets an empty campaign. Existing players stay unassigned
-- until a DM adds them from the users page.
INSERT INTO campaigns (id, dm_id, name, created_at, updated_at)
SELECT lower(hex(randomblob(16))), id, username || '''s campaign',
       strftime('%Y-%m-%dT%H:%M:%SZ', 'now'),
       strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
FROM users
WHERE role = 'dm';

DELETE FROM craft_log;
DELETE FROM craft_cart_lines;
DROP TABLE craft_log;
DROP TABLE inventory_units;

-- Inventory now belongs to a campaign. created_by records which DM added the
-- stack; players may only annotate note fields.
CREATE TABLE inventory_units (
    id          TEXT PRIMARY KEY,
    campaign_id TEXT NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    created_by  TEXT REFERENCES users (id) ON DELETE SET NULL,
    kind        TEXT NOT NULL CHECK (kind IN ('material', 'crafted')),
    form_kind   TEXT NOT NULL CHECK (form_kind IN ('raw', 'item')),
    form_name   TEXT NOT NULL,
    item_id     TEXT REFERENCES items (id) ON DELETE SET NULL,
    name        TEXT NOT NULL,
    rarity      TEXT NOT NULL,
    trait       TEXT,
    trait_qty   INTEGER NOT NULL DEFAULT 0 CHECK (trait_qty >= 0),
    tier        INTEGER NOT NULL DEFAULT 0 CHECK (tier >= 0),
    tags        TEXT NOT NULL DEFAULT '[]',
    quantity    INTEGER NOT NULL DEFAULT 1 CHECK (quantity > 0),
    note        TEXT,
    magic       INTEGER NOT NULL DEFAULT 0,
    created_at  TEXT NOT NULL,
    updated_at  TEXT NOT NULL
);

CREATE INDEX idx_inventory_campaign ON inventory_units (campaign_id);
CREATE INDEX idx_inventory_item ON inventory_units (item_id);
CREATE INDEX idx_inventory_form ON inventory_units (form_kind, form_name);

-- A player submits their whole cart as one request. While it is pending, its
-- materials are reserved by replaying pending requests in submission order, so
-- no separate reservation table is needed.
CREATE TABLE craft_requests (
    id            TEXT PRIMARY KEY,
    campaign_id   TEXT NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    requester_id  TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    status        TEXT NOT NULL CHECK (status IN ('pending', 'approved', 'rejected', 'cancelled')),
    note          TEXT,
    decision_note TEXT,
    decided_by    TEXT REFERENCES users (id) ON DELETE SET NULL,
    created_at    TEXT NOT NULL,
    decided_at    TEXT
);

CREATE INDEX idx_requests_campaign ON craft_requests (campaign_id, status, created_at);
CREATE INDEX idx_requests_requester ON craft_requests (requester_id, created_at);

CREATE TABLE craft_request_lines (
    id              TEXT PRIMARY KEY,
    request_id      TEXT NOT NULL REFERENCES craft_requests (id) ON DELETE CASCADE,
    item_id         TEXT NOT NULL,
    position        INTEGER NOT NULL,
    preferred_trait TEXT NOT NULL DEFAULT '',
    created_at      TEXT NOT NULL
);

CREATE INDEX idx_request_lines_request ON craft_request_lines (request_id, position);

-- The craft log keeps the requester as owner_id and is scoped to the campaign.
CREATE TABLE craft_log (
    id                TEXT PRIMARY KEY,
    campaign_id       TEXT NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    request_id        TEXT REFERENCES craft_requests (id) ON DELETE SET NULL,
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

CREATE INDEX idx_craft_log_campaign ON craft_log (campaign_id, created_at);
CREATE INDEX idx_craft_log_owner ON craft_log (owner_id, created_at);
CREATE INDEX idx_craft_log_unit ON craft_log (inventory_unit_id);
CREATE INDEX idx_craft_log_item ON craft_log (item_id);

-- +goose Down
DROP TABLE craft_log;
DROP TABLE craft_request_lines;
DROP TABLE craft_requests;
DROP TABLE inventory_units;

DROP INDEX idx_users_campaign;
ALTER TABLE users DROP COLUMN campaign_id;
DROP TABLE campaigns;

CREATE TABLE inventory_units (
    id         TEXT PRIMARY KEY,
    owner_id   TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind       TEXT NOT NULL CHECK (kind IN ('material', 'crafted')),
    form_kind  TEXT NOT NULL CHECK (form_kind IN ('raw', 'item')),
    form_name  TEXT NOT NULL,
    item_id    TEXT REFERENCES items (id) ON DELETE SET NULL,
    name       TEXT NOT NULL,
    rarity     TEXT NOT NULL,
    trait      TEXT,
    trait_qty  INTEGER NOT NULL DEFAULT 0 CHECK (trait_qty >= 0),
    tier       INTEGER NOT NULL DEFAULT 0 CHECK (tier >= 0),
    tags       TEXT NOT NULL DEFAULT '[]',
    quantity   INTEGER NOT NULL DEFAULT 1 CHECK (quantity > 0),
    note       TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX idx_inventory_owner ON inventory_units (owner_id);
CREATE INDEX idx_inventory_item ON inventory_units (item_id);
CREATE INDEX idx_inventory_form ON inventory_units (form_kind, form_name);

ALTER TABLE inventory_units ADD COLUMN magic INTEGER NOT NULL DEFAULT 0;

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
