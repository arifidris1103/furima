// Package handler is payment-svc's gRPC layer for PaymentInternalService.
// Envoy never routes this service, so only callers inside the cluster (and
// the admin CLI, connecting directly) can reach it.
package handler

// TODO(week 3): after `make gen`, add a Handler that implements
// paymentv1.PaymentInternalServiceServer: CreatePayment, GetPayment and
// CancelPayment for order-svc.
//
// TODO(week 6): ListHeldPayouts and ReviewPayout. Both need an admin token:
// check authn.FromContext(ctx).Role == authn.RoleAdmin, or return
// codes.PermissionDenied.
//
// Map errors in one place:
//
//	service.ErrNotFound   → codes.NotFound
//	service.ErrWrongState → codes.FailedPrecondition
//	anything else         → codes.Internal (log it, don't leak the details)
