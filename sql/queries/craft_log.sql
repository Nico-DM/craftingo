-- name: CreateCraftLog :one
INSERT INTO craft_log (
    id, owner_id, inventory_unit_id, item_id, name, quantity, rarity, trait,
    trait_qty, tier, magic, tags, recipe, ingredients, created_at
) VALUES (
    sqlc.arg(id), sqlc.arg(owner_id), sqlc.narg(inventory_unit_id),
    sqlc.narg(item_id), sqlc.arg(name), sqlc.arg(quantity), sqlc.arg(rarity),
    sqlc.narg(trait), sqlc.arg(trait_qty), sqlc.arg(tier), sqlc.arg(magic),
    sqlc.arg(tags), sqlc.narg(recipe), sqlc.arg(ingredients), sqlc.arg(created_at)
)
RETURNING *;

-- name: ListCraftLogByUnit :many
SELECT *
FROM craft_log
WHERE inventory_unit_id = sqlc.arg(inventory_unit_id)
ORDER BY created_at, id;

-- name: ListCraftLog :many
SELECT *
FROM craft_log
ORDER BY created_at DESC, id DESC;

-- name: CountCraftLog :one
SELECT COUNT(*) FROM craft_log;
