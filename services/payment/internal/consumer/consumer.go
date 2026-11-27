// Package consumer applies order events to payments:
//
//	order.completed → fraud check 2, then PAID_OUT (the ledger pays the
//	                  seller) or PAYOUT_HELD (an admin decides)
//
// Each message is handled in one transaction together with an inbox insert,
// so a redelivered event can never pay a seller twice.
package consumer

// TODO(week 4): consume the ORDERS stream with the durable consumer
// broker.PaymentConsumer, filtered to order.completed. For each message,
// decode it and call service.Payout. Ack only after the transaction
// commits.
