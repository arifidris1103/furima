// Package service holds listing-svc's business rules. It knows nothing about
// gRPC: internal/handler calls it, and it reads and writes listing_db
// through internal/store.
package service

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/oklog/ulid/v2"

	"github.com/arifidris1103/furima/services/listing/internal/store"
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

// Page sizes for ListListings.
const (
	DefaultPageSize = 20
	MaxPageSize     = 100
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
	q *store.Queries // the methods sqlc generated from queries.sql
}

// New returns a Service that uses pool for every query. The pool is safe to
// share between goroutines, so one Service serves every request.
func New(pool *pgxpool.Pool) *Service {
	return &Service{q: store.New(pool)}
}

// CreateListing checks the input (title 1 to 100 characters, a category,
// price from MinPriceJPY to MaxPriceJPY) and saves a new ON_SALE listing.
func (s *Service) CreateListing(ctx context.Context, sellerID string, in NewListing) (Listing, error) {
	title := strings.TrimSpace(in.Title)
	category := strings.TrimSpace(in.Category)
	switch {
	case sellerID == "":
		return Listing{}, fmt.Errorf("%w: no seller", ErrInvalidInput)
	case title == "" || utf8.RuneCountInString(title) > 100:
		return Listing{}, fmt.Errorf("%w: title must be 1 to 100 characters", ErrInvalidInput)
	case category == "":
		return Listing{}, fmt.Errorf("%w: category is required", ErrInvalidInput)
	case in.PriceJPY < MinPriceJPY || in.PriceJPY > MaxPriceJPY:
		return Listing{}, fmt.Errorf("%w: price must be from ¥%d to ¥%d", ErrInvalidInput, MinPriceJPY, MaxPriceJPY)
	}

	row, err := s.q.CreateListing(ctx, store.CreateListingParams{
		// A ULID is unique like a UUID, but sorts by creation time.
		ID:          ulid.Make().String(),
		SellerID:    sellerID,
		Title:       title,
		Description: strings.TrimSpace(in.Description),
		Category:    category,
		PriceJpy:    in.PriceJPY,
	})
	if err != nil {
		return Listing{}, fmt.Errorf("insert listing: %w", err)
	}
	return toListing(row), nil
}

// GetListing returns one listing, or ErrNotFound.
func (s *Service) GetListing(ctx context.Context, id string) (Listing, error) {
	row, err := s.q.GetListing(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Listing{}, ErrNotFound
	}
	if err != nil {
		return Listing{}, fmt.Errorf("get listing: %w", err)
	}
	return toListing(row), nil
}

// ListListings returns one page of listings, newest first, and the token for
// the next page ("" when there are no more).
func (s *Service) ListListings(ctx context.Context, pageSize int, pageToken string) ([]Listing, string, error) {
	if pageSize <= 0 {
		pageSize = DefaultPageSize
	}
	pageSize = min(pageSize, MaxPageSize)

	// The first page starts "before infinity", which is after every row.
	before := cursor{createdAt: pgtype.Timestamptz{InfinityModifier: pgtype.Infinity, Valid: true}}
	if pageToken != "" {
		var err error
		if before, err = decodeCursor(pageToken); err != nil {
			return nil, "", err
		}
	}

	// Ask for one extra row: if it comes back, there is another page.
	rows, err := s.q.ListListings(ctx, store.ListListingsParams{
		BeforeCreatedAt: before.createdAt,
		BeforeID:        before.id,
		PageSize:        int32(pageSize + 1),
	})
	if err != nil {
		return nil, "", fmt.Errorf("list listings: %w", err)
	}

	next := ""
	if len(rows) > pageSize {
		rows = rows[:pageSize]
		last := rows[len(rows)-1]
		next = encodeCursor(cursor{createdAt: last.CreatedAt, id: last.ID})
	}
	listings := make([]Listing, len(rows))
	for i, row := range rows {
		listings[i] = toListing(row)
	}
	return listings, next, nil
}

// ReserveListing is the race guard. It runs the conditional UPDATE in the
// ReserveListing query, so exactly one order can take an item off sale.
// When no row comes back, it looks the listing up to choose the error: a
// missing listing is ErrNotFound, anything else is ErrNotOnSale.
func (s *Service) ReserveListing(ctx context.Context, listingID, orderID string) (Reservation, error) {
	if listingID == "" || orderID == "" {
		return Reservation{}, fmt.Errorf("%w: listing and order IDs are required", ErrInvalidInput)
	}

	row, err := s.q.ReserveListing(ctx, store.ReserveListingParams{ListingID: listingID, OrderID: orderID})
	if err == nil {
		return Reservation{PriceJPY: row.PriceJpy, SellerID: row.SellerID, Category: row.Category}, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Reservation{}, fmt.Errorf("reserve listing: %w", err)
	}

	// No row changed: either there is no such listing, or another order
	// holds it (or it's sold). One more read tells the two apart.
	if _, err := s.GetListing(ctx, listingID); err != nil {
		return Reservation{}, err // ErrNotFound, or a database error
	}
	return Reservation{}, ErrNotOnSale
}

// MarkSold applies order.paid: RESERVED to SOLD for the order holding the
// item. Changing 0 rows is not an error, because the event was already
// applied.
func (s *Service) MarkSold(ctx context.Context, listingID, orderID string) error {
	if _, err := s.q.MarkSold(ctx, store.MarkSoldParams{ListingID: listingID, OrderID: orderID}); err != nil {
		return fmt.Errorf("mark sold: %w", err)
	}
	return nil
}

// Release applies order.cancelled: the item goes back ON_SALE, but only if
// this order still holds it.
func (s *Service) Release(ctx context.Context, listingID, orderID string) error {
	if _, err := s.q.ReleaseListing(ctx, store.ReleaseListingParams{ListingID: listingID, OrderID: orderID}); err != nil {
		return fmt.Errorf("release listing: %w", err)
	}
	return nil
}

// toListing converts a database row into the service's Listing.
func toListing(row store.Listing) Listing {
	return Listing{
		ID:          row.ID,
		SellerID:    row.SellerID,
		Title:       row.Title,
		Description: row.Description,
		Category:    row.Category,
		PriceJPY:    row.PriceJpy,
		Status:      row.Status,
		CreatedAt:   row.CreatedAt.Time,
		UpdatedAt:   row.UpdatedAt.Time,
	}
}

// cursor marks where a page ends: the last row's (created_at, id).
type cursor struct {
	createdAt pgtype.Timestamptz
	id        string
}

// encodeCursor turns a cursor into an opaque page token. Clients just send
// it back; they shouldn't read it.
func encodeCursor(c cursor) string {
	raw := c.createdAt.Time.UTC().Format(time.RFC3339Nano) + "|" + c.id
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// decodeCursor reverses encodeCursor. A token that doesn't decode is the
// caller's mistake, so it's ErrInvalidInput.
func decodeCursor(token string) (cursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return cursor{}, fmt.Errorf("%w: bad page token", ErrInvalidInput)
	}
	ts, id, ok := strings.Cut(string(raw), "|")
	if !ok {
		return cursor{}, fmt.Errorf("%w: bad page token", ErrInvalidInput)
	}
	t, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		return cursor{}, fmt.Errorf("%w: bad page token", ErrInvalidInput)
	}
	return cursor{createdAt: pgtype.Timestamptz{Time: t, Valid: true}, id: id}, nil
}
