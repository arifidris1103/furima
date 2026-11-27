// Package handler is order-svc's gRPC layer for the public OrderService. It
// turns Protobuf requests into service calls, and service errors into gRPC
// status codes.
package handler

// IdempotencyKeyHeader is the gRPC metadata key PlaceOrder reads the
// client's idempotency key from.
const IdempotencyKeyHeader = "idempotency-key"

// TODO(week 2): after `make gen`, add a Handler that implements
// orderv1.OrderServiceServer. The caller always comes from
// authn.FromContext; PlaceOrder also reads IdempotencyKeyHeader (missing
// key → InvalidArgument).
//
// Map errors in one place:
//
//	service.ErrNotFound       → codes.NotFound
//	service.ErrAlreadySold    → codes.FailedPrecondition
//	service.ErrOwnListing     → codes.FailedPrecondition
//	service.ErrWrongState     → codes.FailedPrecondition
//	service.ErrMissingKey     → codes.InvalidArgument
//	anything else             → codes.Internal (log it, don't leak the details)
