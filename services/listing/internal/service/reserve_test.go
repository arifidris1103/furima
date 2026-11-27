package service_test

import "testing"

// TestReserveListing100Buyers is week 1's "done when" test: 100 buyers press
// Buy on one item at the same moment, and exactly one of them gets it.
//
// Plan:
//  1. Start Postgres 18 with testcontainers-go and run the migrations.
//  2. Insert one ON_SALE listing.
//  3. Start 100 goroutines that each call ReserveListing with their own
//     order ID. Make them wait on one channel and close it, so they all
//     start together.
//  4. Count the results with a sync.WaitGroup and atomic counters.
//  5. Check: exactly 1 success, 99 ErrNotOnSale, and the row is RESERVED
//     with the winner's order ID.
//  6. Call ReserveListing again with the winner's order ID (it must succeed:
//     safe retry) and with a new order ID (ErrNotOnSale).
//
// Run it with the race detector: go test -race ./services/listing/...
func TestReserveListing100Buyers(t *testing.T) {
	t.Skip("TODO(week 1): write this test, then delete this line")
}
