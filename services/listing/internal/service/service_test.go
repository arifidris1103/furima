package service_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/arifidris1103/furima/pkg/testdb"
	"github.com/arifidris1103/furima/services/listing/internal/service"
)

func newService(t *testing.T) *service.Service {
	t.Helper()
	return service.New(testdb.New(t, os.DirFS("../../migrations")))
}

func TestCreateListingRejectsBadInput(t *testing.T) {
	svc := newService(t)
	ok := service.NewListing{Title: "Film camera", Category: "cameras", PriceJPY: 12000}

	tests := []struct {
		name string
		edit func(*service.NewListing)
	}{
		{"empty title", func(in *service.NewListing) { in.Title = "  " }},
		{"title over 100 characters", func(in *service.NewListing) { in.Title = strings.Repeat("あ", 101) }},
		{"no category", func(in *service.NewListing) { in.Category = "" }},
		{"price below ¥300", func(in *service.NewListing) { in.PriceJPY = 299 }},
		{"price above ¥9,999,999", func(in *service.NewListing) { in.PriceJPY = 10_000_000 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := ok
			tt.edit(&in)
			if _, err := svc.CreateListing(context.Background(), "seller-1", in); !errors.Is(err, service.ErrInvalidInput) {
				t.Errorf("err = %v, want ErrInvalidInput", err)
			}
		})
	}
}

func TestListListingsPagesNewestFirst(t *testing.T) {
	ctx := context.Background()
	svc := newService(t)

	var created []string
	for i := range 5 {
		l, err := svc.CreateListing(ctx, "seller-1", service.NewListing{
			Title: fmt.Sprintf("item %d", i), Category: "books", PriceJPY: 500,
		})
		if err != nil {
			t.Fatal(err)
		}
		created = append(created, l.ID)
	}

	// Pages of 2: expect 2, 2, then 1 with no next token.
	var got []string
	token := ""
	for page := 1; ; page++ {
		listings, next, err := svc.ListListings(ctx, 2, token)
		if err != nil {
			t.Fatalf("page %d: %v", page, err)
		}
		for _, l := range listings {
			got = append(got, l.ID)
		}
		if next == "" {
			break
		}
		if page > 5 {
			t.Fatal("too many pages")
		}
		token = next
	}

	if len(got) != len(created) {
		t.Fatalf("got %d listings, want %d", len(got), len(created))
	}
	for i := range got { // newest first: the reverse of creation order
		if want := created[len(created)-1-i]; got[i] != want {
			t.Errorf("listing %d = %s, want %s", i, got[i], want)
		}
	}

	if _, _, err := svc.ListListings(ctx, 2, "not-a-token"); !errors.Is(err, service.ErrInvalidInput) {
		t.Errorf("bad token: %v, want ErrInvalidInput", err)
	}
}

func TestReserveListingUnknownItem(t *testing.T) {
	svc := newService(t)
	if _, err := svc.ReserveListing(context.Background(), "no-such-listing", "order-1"); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}
