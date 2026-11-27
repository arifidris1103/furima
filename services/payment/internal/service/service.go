// Package service holds payment-svc's business rules: creating and
// cancelling payments, applying the PSP's webhooks, and paying sellers.
package service

import (
	"context"
	"errors"
	"time"
)

// Errors that internal/handler turns into gRPC status codes.
var (
	ErrNotFound   = errors.New("payment not found")
	ErrWrongState = errors.New("payment is not in the right state for this")
)

// Payment is one charge for one order.
type Payment struct {
	ID            string
	OrderID       string
	BuyerID       string
	SellerID      string
	AmountJPY     int64
	Category      string
	State         State
	FailureReason string
	PSPChargeID   string
	RiskReview    bool // fraud check 1 said "review": hold the payout
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// CreateRequest is CreatePayment's input from order-svc.
type CreateRequest struct {
	OrderID         string
	AmountJPY       int64
	BuyerID         string
	SellerID        string
	Category        string
	BuyerAccountAge time.Duration
}

// ChargeEvent is one PSP webhook, already signature-checked by
// internal/webhook.
type ChargeEvent struct {
	EventID  string // the PSP's event ID, the primary key of psp_events
	Type     string // "charge.succeeded", "charge.failed" or "charge.refunded"
	ChargeID string
	Reason   string // why a charge failed
}

// Service implements payment-svc's use cases.
type Service struct {
	// TODO(week 3): the pgx pool, the sqlc queries (*store.Queries) and the
	// PSP client. In week 6, a risk.Scorer.
}

// New returns a Service.
func New() *Service {
	return &Service{}
}

var errNotImplemented = errors.New("not implemented yet")

// CreatePayment charges the buyer for an order:
//
//  1. Insert the payment as PENDING. order_id is UNIQUE, so a retry gets
//     the existing payment back.
//  2. Fraud check 1 (week 6). Block: FAILED with reason "risk_blocked" and
//     payment.failed in the outbox, without calling the PSP. Review: set
//     risk_review so the payout is held later.
//  3. POST /charges with the payment ID as the Idempotency-Key. A timeout
//     is not a failure: the payment stays PENDING and the webhook or the
//     sweeper settles it.
//  4. Save the PSP's charge ID.
func (s *Service) CreatePayment(ctx context.Context, req CreateRequest) (Payment, error) {
	return Payment{}, errNotImplemented
}

// GetPayment returns the payment for an order, or ErrNotFound.
func (s *Service) GetPayment(ctx context.Context, orderID string) (Payment, error) {
	return Payment{}, errNotImplemented
}

// CancelPayment settles a payment that never resolved. Ask the PSP for the
// charge's real status first: if it succeeded, the payment becomes
// SUCCEEDED (and payment.succeeded goes out). Otherwise cancel the charge
// and move to CANCELLED. Return the final state either way.
func (s *Service) CancelPayment(ctx context.Context, orderID string) (Payment, error) {
	return Payment{}, errNotImplemented
}

// ApplyChargeEvent applies one PSP webhook in a single transaction: the
// psp_events insert (a duplicate stops here), the state change, and the
// outbox event. A charge.succeeded for a CANCELLED payment means the money
// arrived late, so refund it.
func (s *Service) ApplyChargeEvent(ctx context.Context, ev ChargeEvent) error {
	return errNotImplemented
}

// Payout handles order.completed: fraud check 2, then either PAID_OUT with
// the ledger entries that pay the seller, or PAYOUT_HELD for an admin.
func (s *Service) Payout(ctx context.Context, eventID, orderID string) error {
	return errNotImplemented
}

// ListHeldPayouts returns one page of payments waiting in PAYOUT_HELD.
func (s *Service) ListHeldPayouts(ctx context.Context, pageSize int, pageToken string) ([]Payment, string, error) {
	return nil, "", errNotImplemented
}

// ReviewPayout settles a held payout: approve pays the seller (PAID_OUT),
// reject refunds the buyer (REFUNDED).
func (s *Service) ReviewPayout(ctx context.Context, paymentID string, approve bool, note string) (Payment, error) {
	return Payment{}, errNotImplemented
}
