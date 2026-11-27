-- Queries for listing_db. `make gen` runs sqlc, which turns each annotated
-- query into a Go method in this package.
-- :one returns one row, :many returns rows, :execrows returns how many rows changed.

-- name: GetListing :one
SELECT * FROM listings
WHERE id = $1;

-- TODO(week 1): add the queries below, each with a name annotation above it
-- like GetListing has.
--
-- CreateListing (:one)
--   INSERT a listing and RETURNING *. The handler supplies the id (a ULID)
--   and seller_id (from the caller's JWT), never the client.
--
-- ListListings (:many)
--   Newest first, with keyset pagination: WHERE (created_at, id) < the
--   cursor, ORDER BY created_at DESC, id DESC, LIMIT the page size. The page
--   token is the last row's (created_at, id), encoded.
--
-- ReserveListing (:one)
--   The race guard. One conditional UPDATE moves ON_SALE to RESERVED for an
--   order and RETURNS price_jpy, seller_id and category. If the same order
--   already holds the item, return the row again so retries are safe. No row
--   back means sold, held by another order, or no such listing.
--
-- MarkSold (:execrows)
--   order.paid: RESERVED to SOLD, only WHERE reserved_order_id is that order.
--
-- ReleaseListing (:execrows)
--   order.cancelled: RESERVED to ON_SALE with reserved_order_id = NULL, only
--   if that order still holds the item.
--
-- InsertInboxEvent (:execrows)
--   INSERT INTO inbox ... ON CONFLICT (event_id) DO NOTHING. 0 rows means
--   the event was already processed.
