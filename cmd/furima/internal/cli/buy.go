package cli

// TODO(week 2):
//
//	furima buy <listing-id> [--wait 30s] [--key <idempotency-key>]
//
// Make one idempotency key per run and print it. Call PlaceOrder with the
// key in the "idempotency-key" metadata, and send the same key again if the
// call fails with UNAVAILABLE or a timeout. Then poll GetOrder until the
// order is PAID or CANCELLED, or --wait runs out. --key replays a key by
// hand, to show the duplicate protection working.
//
// Week 5: print the trace ID, so the purchase can be found in Jaeger.
