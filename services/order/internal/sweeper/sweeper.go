// Package sweeper resolves orders whose payment never came back.
//
// Every Interval it claims orders that have been PENDING_PAYMENT for longer
// than Timeout, and calls payment-svc's CancelPayment, which returns the
// payment's true final state:
//
//   - SUCCEEDED: the charge went through after all, so the order becomes PAID.
//   - anything else: the order becomes CANCELLED with reason
//     "payment_timeout", and order.cancelled puts the item back on sale.
package sweeper

import "time"

// Defaults from the design. main.go can override them with SWEEP_INTERVAL
// and PAYMENT_TIMEOUT, for example to shorten them in tests.
const (
	Interval = 30 * time.Second
	Timeout  = 15 * time.Minute
)

// TODO(week 3): a Run(ctx) loop driven by a time.Ticker. Claim orders with
// the ClaimStaleOrders query (FOR UPDATE SKIP LOCKED), so two order-svc
// replicas never sweep the same order. Keep batches small, and return
// cleanly when ctx is cancelled.
