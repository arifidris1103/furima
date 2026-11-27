// Package client implements service.Listings and service.Payments over gRPC,
// so internal/service never imports generated code.
package client

// TODO(week 2): a Listings type that wraps
// listingv1.ListingInternalServiceClient. In week 3, a Payments type that
// wraps paymentv1.PaymentInternalServiceClient.
//
//   - Dial with grpc.NewClient. Add the OpenTelemetry stats handler in week 5.
//   - Give every call a deadline: 2 s is plenty inside the cluster.
//   - Turn status codes back into service errors, for example
//     codes.FailedPrecondition from ReserveListing → service.ErrAlreadySold.
