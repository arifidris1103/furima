-- Queries for payment_db. `make gen` runs sqlc, which turns each annotated
-- query into a Go method in this package.
-- :one returns one row, :many returns rows, :execrows returns how many rows changed.

-- name: GetPaymentByOrder :one
SELECT * FROM payments
WHERE order_id = $1;

-- TODO(week 3): add the queries below, each with a name annotation above it
-- like GetPaymentByOrder has.
--
-- CreatePayment (:one)
--   INSERT ... ON CONFLICT (order_id) DO NOTHING RETURNING *. No row back
--   means a retry: return the existing payment with GetPaymentByOrder.
--
-- SetChargeID (:execrows)
--   Save psp_charge_id once the PSP accepts the charge.
--
-- InsertPSPEvent (:execrows)
--   INSERT INTO psp_events ... ON CONFLICT (event_id) DO NOTHING. 0 rows
--   means this webhook was already applied.
--
-- MarkSucceeded, MarkFailed, MarkCancelled, MarkRefunded (:execrows each)
--   One conditional UPDATE each, guarded by the "from" state. In the same
--   transaction, insert the outbox event (payment.succeeded or
--   payment.failed) where there is one.
--
-- Week 4: HoldPayout and MarkPaidOut (:execrows), InsertLedgerEntry (:exec),
-- InsertOutboxEvent (:exec) and InsertInboxEvent (:execrows).
--
-- Week 6: the fraud counts. CountRecentFailures and CountRecentPurchases
-- (by buyer_id and time window), CountPairOrders (buyer and seller, 7 days),
-- CategoryMedian (percentile_cont(0.5) WITHIN GROUP (ORDER BY amount_jpy)),
-- InsertRiskAssessment, and ListHeldPayouts.
