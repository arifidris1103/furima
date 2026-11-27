// Package consumer applies payment events to orders:
//
//	payment.succeeded → PENDING_PAYMENT to PAID, and order.paid goes out
//	payment.failed    → PENDING_PAYMENT to CANCELLED, and order.cancelled goes out
//
// Each message is handled in one transaction together with an inbox insert
// and the outbox insert, so a redelivered event changes nothing.
package consumer

// TODO(week 4): consume the PAYMENTS stream with the durable consumer
// broker.OrderConsumer. For each message, decode it, then call
// ApplyPaymentSucceeded or ApplyPaymentFailed. Ack only after the
// transaction commits, so a crash means a redelivery, not a lost event.
