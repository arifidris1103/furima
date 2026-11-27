// Package inbox lets a consumer apply each event once, even though NATS
// JetStream delivers at least once.
//
// Inside the transaction that applies an event, insert its ID first:
//
//	INSERT INTO inbox (event_id) VALUES ($1) ON CONFLICT (event_id) DO NOTHING
//
// If that changes 0 rows, the event was already applied: commit, ack the
// message and stop. Because the insert and the change commit together, a
// crash can never leave one without the other.
package inbox

// TODO(week 4): Seen(ctx, tx pgx.Tx, eventID string) (bool, error), which
// runs the insert above and reports true when the row already existed.
