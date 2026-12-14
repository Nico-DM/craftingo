-- name: CreateCampaign :one
INSERT INTO campaigns (id, dm_id, name, created_at, updated_at)
VALUES (sqlc.arg(id), sqlc.arg(dm_id), sqlc.arg(name), sqlc.arg(created_at), sqlc.arg(updated_at))
RETURNING *;

-- name: GetCampaign :one
SELECT *
FROM campaigns
WHERE id = sqlc.arg(id);

-- name: GetCampaignByDM :one
SELECT *
FROM campaigns
WHERE dm_id = sqlc.arg(dm_id);

-- name: ListCampaigns :many
SELECT *
FROM campaigns
ORDER BY name;

-- name: UpdateCampaignName :exec
UPDATE campaigns
SET name = sqlc.arg(name), updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id);
