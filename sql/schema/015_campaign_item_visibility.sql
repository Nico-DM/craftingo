-- +goose Up
-- Item visibility is per campaign. The items.visible column remains the
-- dataset default; a row here overrides it for one campaign.
CREATE TABLE campaign_item_visibility (
    campaign_id TEXT NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    item_id     TEXT NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    visible     INTEGER NOT NULL CHECK (visible IN (0, 1)),
    updated_at  TEXT NOT NULL,
    PRIMARY KEY (campaign_id, item_id)
);

CREATE INDEX idx_item_visibility_campaign ON campaign_item_visibility (campaign_id);

-- +goose Down
DROP TABLE campaign_item_visibility;
