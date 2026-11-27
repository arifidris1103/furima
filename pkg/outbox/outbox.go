// Package outbox makes "the change is saved" and "the event will be
// published" the same fact.
//
// A service saves each event in its outbox table inside the same
// transaction as the state change the event describes. A background relay
// then publishes saved events to NATS JetStream and marks them published.
// If the service crashes in between, the relay simply publishes the event
// after the restart.
//
// The relay can publish an event twice (published, then crashed before
// marking it), so every consumer dedupes with pkg/inbox, and JetStream drops
// copies that share a Nats-Msg-Id.
package outbox

// Event is one row waiting in the outbox table.
type Event struct {
	ID          string // event_id, sent as the Nats-Msg-Id header
	Subject     string // for example "order.paid"
	Key         string // the order ID, sent as the Furima-Key header
	Payload     []byte // the Protobuf-encoded eventsv1 message
	Traceparent string // W3C trace context of the request that caused it
}

// TODO(week 4): Write(ctx, tx pgx.Tx, ev Event) error. It must use the
// caller's transaction, never its own:
//
//	INSERT INTO outbox (event_id, subject, key, payload, traceparent)
//	VALUES ($1, $2, $3, $4, $5)
//
// TODO(week 4): Relay(ctx, pool, js). Every 200 ms, until ctx is done:
//
//	BEGIN;
//	SELECT id, event_id, subject, key, payload, traceparent
//	  FROM outbox WHERE published_at IS NULL
//	  ORDER BY id LIMIT 100
//	  FOR UPDATE SKIP LOCKED;   -- two replicas never take the same rows
//	-- publish each one and wait for JetStream's ack
//	UPDATE outbox SET published_at = now() WHERE id = ANY($1);
//	COMMIT;
