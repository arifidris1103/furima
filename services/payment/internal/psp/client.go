// Package psp is payment-svc's client for the payment provider: the fake PSP
// in development.
//
// Every call has a 2-second timeout, retries with jittered backoff using the
// same Idempotency-Key, and goes through a circuit breaker
// (mercari/go-circuitbreaker), so a dead PSP fails fast instead of piling up
// slow requests.
package psp

import (
	"context"
	"errors"
	"net/http"
	"time"
)

// ErrUnknownOutcome means the PSP may or may not have charged the buyer: the
// call timed out, or the connection dropped after the request was sent.
// Never treat it as a failure. Keep the payment PENDING and let the webhook
// or the sweeper settle it.
var ErrUnknownOutcome = errors.New("psp: outcome unknown")

// ErrUnavailable means the circuit breaker is open: the PSP has been failing
// and isn't being called right now. Nothing was charged.
var ErrUnavailable = errors.New("psp: unavailable")

// Config sets up a Client.
type Config struct {
	BaseURL     string        // e.g. http://localhost:8090
	Timeout     time.Duration // per attempt; 2s in the design
	MaxAttempts int           // including the first try
}

// Charge is the PSP's view of one charge.
type Charge struct {
	ID     string
	Status string // "pending", "succeeded", "failed", "cancelled" or "refunded"
}

// Client talks to the PSP's HTTP API.
type Client struct {
	cfg  Config
	http *http.Client
}

// New returns a Client.
func New(cfg Config) *Client {
	return &Client{cfg: cfg, http: &http.Client{Timeout: cfg.Timeout}}
}

var errNotImplemented = errors.New("not implemented yet")

// CreateCharge asks the PSP to charge amountJPY. The PSP returns the same
// charge for the same idempotencyKey, so retries can't charge twice: use
// the payment ID as the key.
//
// TODO(week 3): POST /charges with the Idempotency-Key header. Retry only
// timeouts, connection errors and 5xx responses. Return ErrUnknownOutcome
// when every attempt ended without a clear answer.
func (c *Client) CreateCharge(ctx context.Context, idempotencyKey string, amountJPY int64) (Charge, error) {
	return Charge{}, errNotImplemented
}

// GetCharge returns a charge's current status. The sweeper relies on it.
func (c *Client) GetCharge(ctx context.Context, chargeID string) (Charge, error) {
	return Charge{}, errNotImplemented
}

// CancelCharge cancels a charge that hasn't completed yet.
func (c *Client) CancelCharge(ctx context.Context, chargeID string) (Charge, error) {
	return Charge{}, errNotImplemented
}

// Refund refunds a charge that succeeded.
func (c *Client) Refund(ctx context.Context, chargeID string) (Charge, error) {
	return Charge{}, errNotImplemented
}
