// Package service holds listing-svc's business rules. It knows nothing about
// gRPC: internal/handler calls it, and it reads and writes listing_db
// through internal/store.
package service

import (
	"context"
	"errors"
	"time"
)

// Errors that internal/handler turns into gRPC status codes.
var (
	ErrNotFound     = errors.New("listing not found")
	ErrNotOnSale    = errors.New("listing is not on sale")
	ErrInvalidInput = errors.New("invalid listing")
)

// Status values, stored as text in listings.status.
const (
	StatusOnSale   = "ON_SALE"
	StatusReserved = "RESERVED"
	StatusSold     = "SOLD"
)

// Price limits for a listing, in yen. The migration enforces them too.
const (
	MinPriceJPY = 300
	MaxPriceJPY = 9_999_999
)

// Listing is one item for sale.
type Listing struct {
	ID          string
	SellerID    string
	Title       string
	Description string
	Category    string
	PriceJPY    int64
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewListing is what a seller sends to create a listing.
type NewListing struct {
	Title       string
	Description string
	Category    string
	PriceJPY    int64
}

// Reservation is what order-svc gets back when it reserves an item.
type Reservation struct {
	PriceJPY int64
	SellerID string
	Category string
}

// Service implements listing-svc's use cases.
type Service struct {
	// TODO(week 1): the pgx pool and the sqlc queries (*store.Queries).
}

// New returns a Service.
func New() *Service {
	return &Service{}
}

var errNotImplemented = errors.New("not implemented yet")

// CreateListing checks the input (title 1 to 100 characters, price from
// MinPriceJPY to MaxPriceJPY) and saves a new ON_SALE listing.
func (s *Service) CreateListing(ctx context.Context, sellerID string, in NewListing) (Listing, error) {
	return Listing{}, errNotImplemented
}

// GetListing returns one listing, or ErrNotFound.
func (s *Service) GetListing(ctx context.Context, id string) (Listing, error) {
	return Listing{}, errNotImplemented
}

// ListListings returns one page of listings, newest first, and the token for
// the next page ("" when there are no more).
func (s *Service) ListListings(ctx context.Context, pageSize int, pageToken string) ([]Listing, string, error) {
	return nil, "", errNotImplemented
}

// ReserveListing is the race guard. It runs the conditional UPDATE in the
// ReserveListing query, so exactly one order can take an item off sale.
// When no row comes back, look the listing up to choose the error: a
// missing listing is ErrNotFound, anything else is ErrNotOnSale.
func (s *Service) ReserveListing(ctx context.Context, listingID, orderID string) (Reservation, error) {
	return Reservation{}, errNotImplemented
}

// MarkSold applies order.paid: RESERVED to SOLD for the order holding the
// item. Changing 0 rows is not an error, because the event was already
// applied.
func (s *Service) MarkSold(ctx context.Context, listingID, orderID string) error {
	return errNotImplemented
}

// Release applies order.cancelled: the item goes back ON_SALE, but only if
// this order still holds it.
func (s *Service) Release(ctx context.Context, listingID, orderID string) error {
	return errNotImplemented
}
