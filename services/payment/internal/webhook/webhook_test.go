package webhook_test

import "testing"

// TestBadSignature: a webhook with a wrong or missing signature gets 401
// and changes nothing in the database.
func TestBadSignature(t *testing.T) {
	t.Skip("TODO(week 3): write this test, then delete this line")
}

// TestDuplicateEvent: sending the same charge.succeeded twice gets 200 both
// times, but the payment moves once and only one outbox event is written.
func TestDuplicateEvent(t *testing.T) {
	t.Skip("TODO(week 3): write this test, then delete this line")
}
