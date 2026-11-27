// Package consumer applies order events to listings:
//
//	order.paid      → RESERVED to SOLD
//	order.cancelled → RESERVED to ON_SALE, only if this order still holds the item
//
// Each message is handled in one transaction together with an inbox insert,
// so a redelivered event changes nothing.
package consumer

// TODO(week 4): consume the ORDERS stream with the durable consumer
// broker.ListingConsumer, filtered to order.paid and order.cancelled. For
// each message:
//
//  1. Decode the eventsv1 message.
//  2. Begin a transaction. If the inbox insert changes 0 rows, the event was
//     already applied: commit, ack and stop.
//  3. Call MarkSold or Release with the event's order ID. Changing 0 rows is
//     fine: the listing has already moved on.
//  4. Commit, then ack. On an error, don't ack: JetStream redelivers after
//     broker.AckWait, up to broker.MaxDeliver times, and then the message
//     goes to the DLQ.
