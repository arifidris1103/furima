// Package webhook serves POST /webhooks/psp, where the PSP reports what
// happened to each charge. The PSP may send an event twice, or out of order,
// so applying one has to be idempotent.
package webhook

import (
	"net/http"
)

// SignatureHeader carries hex(HMAC-SHA256(secret, raw request body)). The
// fake PSP signs every webhook this way.
const SignatureHeader = "PSP-Signature"

// MaxBodyBytes caps how much of a webhook body is read.
const MaxBodyBytes = 64 << 10

// Handler handles the PSP's webhooks.
type Handler struct {
	secret []byte
	// TODO(week 3): the service that applies charge events.
}

// New returns a Handler that checks signatures with secret.
func New(secret string) *Handler {
	return &Handler{secret: []byte(secret)}
}

// ServeHTTP checks the signature before anything else, then applies the
// event.
//
// TODO(week 3):
//  1. Read the raw body through http.MaxBytesReader. The signature covers
//     these exact bytes, so check it before decoding anything.
//  2. Compute HMAC-SHA256 of the body with h.secret and compare it with the
//     header using hmac.Equal, which takes the same time whether or not the
//     bytes match. A mismatch gets 401 and nothing else happens.
//  3. Decode {event_id, type, charge_id, reason}.
//  4. Apply it in one transaction: the psp_events insert (0 rows means a
//     duplicate: reply 200 and stop), the state change guarded by the
//     current state, and the outbox event.
//  5. Reply 200 only after the commit, so the PSP retries if we crashed.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "not implemented yet", http.StatusNotImplemented)
}
