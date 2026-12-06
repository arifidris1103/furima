-- Queries for listing_db. `sqlc generate` turns each annotated query into a
-- Go method in this package.
-- :one returns one row, :many returns rows, :execrows returns how many rows changed.

-- name: GetListing :one
SELECT * FROM listings
WHERE id = $1;

-- name: CreateListing :one
-- The service makes the id (a ULID) and takes seller_id from the caller's
-- JWT, never from the request.
INSERT INTO listings (id, seller_id, title, description, category, price_jpy)
VALUES (@id, @seller_id, @title, @description, @category, @price_jpy)
RETURNING *;

-- name: ListListings :many
-- Newest first, one page at a time. A page starts after the cursor, the
-- (created_at, id) of the last row on the previous page. The id breaks ties
-- between rows created in the same microsecond.
SELECT * FROM listings
WHERE (created_at, id) < (@before_created_at::timestamptz, @before_id::text)
ORDER BY created_at DESC, id DESC
LIMIT @page_size;

-- name: MarkSold :execrows
-- order.paid: only the order holding the item can mark it sold.
UPDATE listings
SET status = 'SOLD', updated_at = now()
WHERE id = @listing_id::text
  AND status = 'RESERVED'
  AND reserved_order_id = @order_id::text;

-- name: ReleaseListing :execrows
-- order.cancelled: back on sale, but only if this order still holds it.
UPDATE listings
SET status = 'ON_SALE', reserved_order_id = NULL, updated_at = now()
WHERE id = @listing_id::text
  AND status = 'RESERVED'
  AND reserved_order_id = @order_id::text;

-- name: InsertInboxEvent :execrows
-- 0 rows means this event was already applied.
INSERT INTO inbox (event_id) VALUES ($1)
ON CONFLICT (event_id) DO NOTHING;

-- name: ReserveListing :one
-- The race guard: of two orders racing for the same item, only one UPDATE
-- matches. If this order already holds the item, the row comes back again,
-- so a retry is safe. No row means sold, held by another order, or no such
-- listing.
UPDATE listings
SET status = 'RESERVED', reserved_order_id = @order_id::text, updated_at = now()
WHERE id = @listing_id::text
  AND (status = 'ON_SALE'
       OR (status = 'RESERVED' AND reserved_order_id = @order_id::text))
RETURNING price_jpy, seller_id, category;
