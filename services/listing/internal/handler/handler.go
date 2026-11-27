// Package handler is listing-svc's gRPC layer. It turns Protobuf requests
// into service calls, and service errors into gRPC status codes.
//
// Protobuf types stay in this package. internal/service never imports
// gen/go, so business rules can be tested without gRPC.
package handler

// TODO(week 1): after `make gen`, add a Handler that implements
// listingv1.ListingServiceServer (CreateListing, GetListing, ListListings)
// and listingv1.ListingInternalServiceServer (ReserveListing). Embed the
// generated Unimplemented...Server structs.
//
// Map errors in one place:
//
//	service.ErrNotFound     → codes.NotFound
//	service.ErrNotOnSale    → codes.FailedPrecondition
//	service.ErrInvalidInput → codes.InvalidArgument
//	anything else           → codes.Internal (log it, don't leak the details)
//
// CreateListing takes the seller from authn.FromContext, never from the
// request body.
