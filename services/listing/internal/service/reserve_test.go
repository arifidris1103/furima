package service_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/arifidris1103/furima/pkg/testdb"
	"github.com/arifidris1103/furima/services/listing/internal/service"
)

// TestReserveListing100Buyers is week 1's "done when" test: 100 buyers press
// Buy on one item at the same moment, and exactly one of them gets it.
//
// Run it with the race detector: go test -race ./services/listing/...
func TestReserveListing100Buyers(t *testing.T) {
	ctx := context.Background()

	// 1. A fresh database with listing-svc's tables.
	pool := testdb.New(t, os.DirFS("../../migrations"))
	svc := service.New(pool)

	// 2. One item for sale.
	item, err := svc.CreateListing(ctx, "seller-1", service.NewListing{
		Title: "Film camera", Category: "cameras", PriceJPY: 12000,
	})
	if err != nil {
		t.Fatalf("create listing: %v", err)
	}

	const buyers = 100
	var wins, losses atomic.Int64 // safe to add to from many goroutines at once
	var mu sync.Mutex             // guards winner
	var winner string             // the order ID that got the item

	start := make(chan struct{})
	var wg sync.WaitGroup

	for i := range buyers {
		wg.Go(func() {
			orderID := fmt.Sprintf("order-%03d", i)

			<-start

			_, err := svc.ReserveListing(ctx, item.ID, orderID)

			switch {
			case err == nil:
				wins.Add(1)

				mu.Lock()
				winner = orderID
				mu.Unlock()

			case errors.Is(err, service.ErrNotOnSale):
				losses.Add(1)

			default:
				t.Errorf("unexpected reservation error: %v", err)
			}
		})
	}

	close(start)
	wg.Wait()

	// 5. Exactly one winner, and the row says RESERVED.
	if wins.Load() != 1 || losses.Load() != buyers-1 {
		t.Fatalf("got %d winners and %d losers, want 1 and %d", wins.Load(), losses.Load(), buyers-1)
	}
	got, err := svc.GetListing(ctx, item.ID)
	if err != nil {
		t.Fatalf("get listing: %v", err)
	}
	if got.Status != service.StatusReserved {
		t.Errorf("status = %s, want %s", got.Status, service.StatusReserved)
	}

	// 6. The winner can retry safely; a new order still can't have it.
	if _, err := svc.ReserveListing(ctx, item.ID, winner); err != nil {
		t.Errorf("winner's retry: %v, want success", err)
	}
	if _, err := svc.ReserveListing(ctx, item.ID, "order-late"); !errors.Is(err, service.ErrNotOnSale) {
		t.Errorf("late order: %v, want ErrNotOnSale", err)
	}
}
