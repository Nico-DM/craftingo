-- name: ListItemVisibility :many
SELECT *
FROM campaign_item_visibility
WHERE campaign_id = sqlc.arg(campaign_id);

-- name: SetItemVisibility :exec
INSERT INTO campaign_item_visibility (campaign_id, item_id, visible, updated_at)
VALUES (sqlc.arg(campaign_id), sqlc.arg(item_id), sqlc.arg(visible), sqlc.arg(updated_at))
ON CONFLICT (campaign_id, item_id) DO UPDATE SET
    visible = excluded.visible,
    updated_at = excluded.updated_at;
