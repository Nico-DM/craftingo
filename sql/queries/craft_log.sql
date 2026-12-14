-- name: CreateCraftLog :one
INSERT INTO craft_log (
    id, campaign_id, request_id, owner_id, inventory_unit_id, item_id, name,
    quantity, rarity, trait, trait_qty, magic, tags, recipe, ingredients,
    created_at
) VALUES (
    sqlc.arg(id), sqlc.arg(campaign_id), sqlc.narg(request_id), sqlc.arg(owner_id),
    sqlc.narg(inventory_unit_id), sqlc.narg(item_id), sqlc.arg(name),
    sqlc.arg(quantity), sqlc.arg(rarity), sqlc.narg(trait), sqlc.arg(trait_qty),
    sqlc.arg(magic), sqlc.arg(tags), sqlc.narg(recipe), sqlc.arg(ingredients),
    sqlc.arg(created_at)
)
RETURNING *;

-- name: ListCraftLogByUnit :many
SELECT *
FROM craft_log
WHERE inventory_unit_id = sqlc.arg(inventory_unit_id)
ORDER BY created_at, id;

-- name: ListCraftLogByCampaign :many
SELECT *
FROM craft_log
WHERE campaign_id = sqlc.arg(campaign_id)
ORDER BY created_at DESC, id DESC;

-- name: CountCraftLogByCampaign :one
SELECT COUNT(*)
FROM craft_log
WHERE campaign_id = sqlc.arg(campaign_id);
