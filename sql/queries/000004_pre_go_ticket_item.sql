-- name: GetTicketItemById :one
SELECT
    id,
    name,
    description,
    stock_initial,
    stock_available,
    is_stock_prepared,
    price_original,
    price_flash,
    sale_start_time,
    sale_end_time,
    status,
    activity_id,
    updated_at,
    created_at
FROM
    pre_go_ticket_item
WHERE
    id = $1;

-- name: GetTicketItemsByActivityId :many
SELECT * FROM pre_go_ticket_item WHERE activity_id = $1 ORDER BY id;

-- name: GetActiveTicketItems :many
SELECT * FROM pre_go_ticket_item WHERE status = 1 ORDER BY sale_start_time;

-- name: CreateTicketItem :one
INSERT INTO pre_go_ticket_item (
    name, description, stock_initial, stock_available,
    is_stock_prepared, price_original, price_flash,
    sale_start_time, sale_end_time, status, activity_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
) RETURNING *;

-- name: UpdateTicketItemStock :exec
UPDATE pre_go_ticket_item SET stock_available = $2, updated_at = CURRENT_TIMESTAMP WHERE id = $1;

-- name: UpdateTicketItemStatus :exec
UPDATE pre_go_ticket_item SET status = $2, updated_at = CURRENT_TIMESTAMP WHERE id = $1;

-- name: SetStockPrepared :exec
UPDATE pre_go_ticket_item SET is_stock_prepared = $2, updated_at = CURRENT_TIMESTAMP WHERE id = $1;

-- name: DecrementStock :one
UPDATE pre_go_ticket_item
SET stock_available = stock_available - 1, updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND stock_available > 0
RETURNING *;

-- name: DeleteTicketItem :exec
DELETE FROM pre_go_ticket_item WHERE id = $1;