package service_test

import "testing"

// TestPlaceOrderSameKeyFiveTimes is half of week 2's "done when": send
// PlaceOrder 5 times at once with one idempotency key and get exactly 1
// order and 1 CreatePayment call. Fake Listings and Payments are enough;
// use a real Postgres for the orders table.
func TestPlaceOrderSameKeyFiveTimes(t *testing.T) {
	t.Skip("TODO(week 2): write this test, then delete this line")
}

// TestPlaceOrderSoldItem is the other half: when listing-svc says the item
// is gone, PlaceOrder returns ErrAlreadySold and the order ends CANCELLED
// with reason "already_sold".
func TestPlaceOrderSoldItem(t *testing.T) {
	t.Skip("TODO(week 2): write this test, then delete this line")
}
