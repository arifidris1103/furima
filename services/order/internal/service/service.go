// Package service holds order-svc's business rules: the checkout flow in
// PlaceOrder and the order state machine (state.go).
package service

import (
	"context"
	"errors"
	"time"
)

// Errors that internal/handler turns into gRPC status codes.
var (
	// ErrNotFound is also what callers get for someone else's order, so
	// order IDs don't reveal anything.
	ErrNotFound    = errors.New("order not found")
	ErrAlreadySold = errors.New("listing is already sold")
	ErrOwnListing  = errors.New("you can't buy your own listing")
	ErrWrongState  = errors.New("order is not in the right state for this")
	ErrMissingKey  = errors.New("an idempotency key is required")
)

// Order is one purchase of one listing.
type Order struct {
	ID             string
	ListingID      string
	BuyerID        string
	SellerID       string
	PriceJPY       int64
	State          State
	IdempotencyKey string
	PaymentID      string
	TrackingNo     string
	CancelReason   string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Reservation is listing-svc's answer to ReserveListing.
type Reservation struct {
	PriceJPY int64
	SellerID string
	Category string
}

// PaymentRequest is what checkout sends to payment-svc's CreatePayment.
type PaymentRequest struct {
	OrderID         string
	AmountJPY       int64
	BuyerID         string
	SellerID        string
	Category        string
	BuyerAccountAge time.Duration
}

// Payment is payment-svc's view of an order's payment.
type Payment struct {
	ID            string
	State         string // for example "PENDING", "SUCCEEDED" or "FAILED"
	FailureReason string
}

// Listings is what checkout needs from listing-svc. internal/client
// implements it over gRPC, and tests can pass a fake.
type Listings interface {
	ReserveListing(ctx context.Context, listingID, orderID string) (Reservation, error)
}

// Payments is what checkout and the sweeper need from payment-svc.
type Payments interface {
	CreatePayment(ctx context.Context, req PaymentRequest) (Payment, error)
	CancelPayment(ctx context.Context, orderID string) (Payment, error)
}

// Service implements order-svc's use cases.
type Service struct {
	listings Listings
	payments Payments
	// TODO(week 2): the pgx pool and the sqlc queries (*store.Queries).
}

// New returns a Service that reaches listing-svc and payment-svc through
// the given clients.
func New(listings Listings, payments Payments) *Service {
	return &Service{listings: listings, payments: payments}
}

var errNotImplemented = errors.New("not implemented yet")

// PlaceOrder runs checkout for one listing:
//
//  1. Insert the order as CREATED. UNIQUE(buyer_id, idempotency_key) means a
//     retry with the same key finds the existing order: return it as it is.
//  2. ReserveListing. If the item is gone, cancel the order with reason
//     "already_sold" and return ErrAlreadySold.
//  3. CREATED to PENDING_PAYMENT, saving the price and the seller.
//  4. CreatePayment. A FAILED payment cancels the order straight away. If
//     payment-svc can't be reached, the outcome is unknown: leave the order
//     PENDING_PAYMENT and let the sweeper resolve it.
func (s *Service) PlaceOrder(ctx context.Context, buyerID, listingID, idempotencyKey string, buyerAccountAge time.Duration) (Order, error) {
	return Order{}, errNotImplemented
}

// GetOrder returns an order the caller bought or sold. Anyone else gets
// ErrNotFound.
func (s *Service) GetOrder(ctx context.Context, callerID, orderID string) (Order, error) {
	return Order{}, errNotImplemented
}

// ListMyOrders returns one page of the caller's orders, as buyer or seller,
// newest first, and the token for the next page ("" when there are no more).
func (s *Service) ListMyOrders(ctx context.Context, callerID string, pageSize int, pageToken string) ([]Order, string, error) {
	return nil, "", errNotImplemented
}

// MarkShipped is for the seller: PAID to SHIPPED, saving the tracking number.
func (s *Service) MarkShipped(ctx context.Context, sellerID, orderID, trackingNo string) (Order, error) {
	return Order{}, errNotImplemented
}

// ConfirmReceipt is for the buyer: SHIPPED to COMPLETED, with
// order.completed written to the outbox in the same transaction.
func (s *Service) ConfirmReceipt(ctx context.Context, buyerID, orderID string) (Order, error) {
	return Order{}, errNotImplemented
}

// ApplyPaymentSucceeded handles payment.succeeded: PENDING_PAYMENT to PAID,
// with order.paid written to the outbox in the same transaction.
func (s *Service) ApplyPaymentSucceeded(ctx context.Context, eventID, orderID, paymentID string) error {
	return errNotImplemented
}

// ApplyPaymentFailed handles payment.failed: the order becomes CANCELLED with
// reason "payment_failed", and order.cancelled goes into the outbox.
func (s *Service) ApplyPaymentFailed(ctx context.Context, eventID, orderID, reason string) error {
	return errNotImplemented
}
