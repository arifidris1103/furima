// Package broker keeps Furima's NATS JetStream layout in one place: stream
// names, subjects, consumer names and delivery settings. Each service makes
// sure its streams exist at startup (creating a stream that already exists
// is fine), so there is no separate setup step.
package broker

import "time"

// Streams. Messages are stored on disk until every consumer has acked them.
const (
	StreamOrders   = "ORDERS"   // subjects order.*
	StreamPayments = "PAYMENTS" // subjects payment.*
	StreamDLQ      = "DLQ"      // subjects dlq.*: messages that failed MaxDeliver times
)

// Subjects.
const (
	SubjectOrderPaid        = "order.paid"
	SubjectOrderCancelled   = "order.cancelled"
	SubjectOrderCompleted   = "order.completed"
	SubjectPaymentSucceeded = "payment.succeeded"
	SubjectPaymentFailed    = "payment.failed"
)

// Durable consumers, one per service. Each remembers where it stopped,
// even across restarts.
const (
	ListingConsumer = "listing-svc" // order.paid, order.cancelled
	OrderConsumer   = "order-svc"   // payment.succeeded, payment.failed
	PaymentConsumer = "payment-svc" // order.completed
)

// Delivery settings from the design.
const (
	// AckWait is how long JetStream waits for an ack before redelivering.
	AckWait = 30 * time.Second
	// MaxDeliver is how many times a message is tried. After the last
	// failure the consumer copies it to the DLQ stream and acks it.
	MaxDeliver = 5
	// DuplicateWindow is how long JetStream remembers Nats-Msg-Id values.
	DuplicateWindow = 2 * time.Minute
)

// Message headers.
const (
	HeaderMsgID       = "Nats-Msg-Id" // JetStream's dedupe header: the event ID
	HeaderKey         = "Furima-Key"  // the order ID
	HeaderTraceparent = "traceparent" // W3C trace context
)

// TODO(week 4): EnsureStreams(ctx, js) error, which creates or updates
// ORDERS, PAYMENTS and DLQ with file storage and Duplicates set to
// DuplicateWindow (github.com/nats-io/nats.go/jetstream).
//
// TODO(week 4): a small Consume helper for the services: a durable pull
// consumer with AckWait and MaxDeliver, which moves a message to the DLQ on
// its last failed delivery.
