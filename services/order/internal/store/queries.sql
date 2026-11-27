-- Queries for order_db. `make gen` runs sqlc, which turns each annotated
-- query into a Go method in this package.
-- :one returns one row, :many returns rows, :execrows returns how many rows changed.

-- name: GetOrder :one
SELECT * FROM orders
WHERE id = $1;

-- TODO(week 2): add the queries below, each with a name annotation above it
-- like GetOrder has.
--
-- CreateOrder (:one)
--   INSERT ... ON CONFLICT (buyer_id, idempotency_key) DO NOTHING RETURNING *.
--   No row back means the key was used before: load that order with
--   GetOrderByKey and return it unchanged.
--
-- GetOrderByKey (:one)
--   WHERE buyer_id = $1 AND idempotency_key = $2.
--
-- MarkPendingPayment (:execrows)
--   CREATED to PENDING_PAYMENT, saving seller_id and price_jpy from
--   ReserveListing.
--
-- MarkPaid, MarkShipped, CompleteOrder, CancelOrder (:execrows each)
--   One conditional UPDATE each: SET state = <to> WHERE id = $1 AND
--   state = <from>. MarkShipped also checks seller_id and CompleteOrder
--   checks buyer_id. CancelOrder accepts CREATED or PENDING_PAYMENT and
--   records cancel_reason.
--
-- ListMyOrders (:many)
--   WHERE buyer_id = $1 OR seller_id = $1, newest first, keyset pagination.
--
-- ClaimStaleOrders (:many), for the sweeper in week 3
--   WHERE state = 'PENDING_PAYMENT' AND updated_at < now() - the timeout,
--   ORDER BY updated_at LIMIT 50 FOR UPDATE SKIP LOCKED.
--
-- InsertOutboxEvent (:exec) and InsertInboxEvent (:execrows), in week 4.
