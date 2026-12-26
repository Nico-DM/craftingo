-- name: CreateCraftRequest :one
INSERT INTO craft_requests (id, campaign_id, requester_id, status, note, created_at)
VALUES (sqlc.arg(id), sqlc.arg(campaign_id), sqlc.arg(requester_id), 'pending',
        sqlc.narg(note), sqlc.arg(created_at))
RETURNING *;

-- name: CreateCraftRequestLine :one
INSERT INTO craft_request_lines (id, request_id, item_id, position, preferred_trait, selection, created_at)
VALUES (sqlc.arg(id), sqlc.arg(request_id), sqlc.arg(item_id), sqlc.arg(position),
        sqlc.arg(preferred_trait), sqlc.arg(selection), sqlc.arg(created_at))
RETURNING *;

-- name: GetCraftRequest :one
SELECT *
FROM craft_requests
WHERE id = sqlc.arg(id);

-- name: GetCraftRequestForCampaign :one
SELECT *
FROM craft_requests
WHERE id = sqlc.arg(id) AND campaign_id = sqlc.arg(campaign_id);

-- name: ListCraftRequestsByRequester :many
SELECT *
FROM craft_requests
WHERE requester_id = sqlc.arg(requester_id)
ORDER BY created_at DESC, id DESC;

-- name: ListCraftRequestsByCampaign :many
SELECT *
FROM craft_requests
WHERE campaign_id = sqlc.arg(campaign_id)
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(row_limit);

-- name: ListPendingCraftRequests :many
SELECT *
FROM craft_requests
WHERE campaign_id = sqlc.arg(campaign_id) AND status = 'pending'
ORDER BY created_at, id;

-- name: CountPendingCraftRequests :one
SELECT COUNT(*)
FROM craft_requests
WHERE campaign_id = sqlc.arg(campaign_id) AND status = 'pending';

-- name: CountPendingCraftRequestsByRequester :one
SELECT COUNT(*)
FROM craft_requests
WHERE requester_id = sqlc.arg(requester_id) AND status = 'pending';

-- name: ListCraftRequestLines :many
SELECT *
FROM craft_request_lines
WHERE request_id = sqlc.arg(request_id)
ORDER BY position, created_at, id;

-- name: DecideCraftRequest :exec
UPDATE craft_requests
SET status = sqlc.arg(status),
    decision_note = sqlc.narg(decision_note),
    decided_by = sqlc.narg(decided_by),
    decided_at = sqlc.arg(decided_at)
WHERE id = sqlc.arg(id) AND status = 'pending';

-- name: CancelCraftRequest :exec
UPDATE craft_requests
SET status = 'cancelled', decided_at = sqlc.arg(decided_at)
WHERE id = sqlc.arg(id) AND requester_id = sqlc.arg(requester_id) AND status = 'pending';

-- name: CancelPendingRequestsForRequester :exec
UPDATE craft_requests
SET status = 'cancelled', decided_at = sqlc.arg(decided_at)
WHERE campaign_id = sqlc.arg(campaign_id)
  AND requester_id = sqlc.arg(requester_id)
  AND status = 'pending';
