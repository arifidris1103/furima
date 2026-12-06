// Package handler is listing-svc's gRPC layer. It turns Protobuf requests
// into service calls, and service errors into gRPC status codes.
//
// Protobuf types stay in this package. internal/service never imports
// gen/go, so business rules can be tested without gRPC.
package handler

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	listingv1 "github.com/arifidris1103/furima/gen/go/furima/listing/v1"
	"github.com/arifidris1103/furima/pkg/authn"
	"github.com/arifidris1103/furima/services/listing/internal/service"
)

// Handler implements both of listing-svc's gRPC services. Embedding the
// generated Unimplemented structs means a method added to the .proto later
// returns "Unimplemented" until it's written, instead of breaking the build.
type Handler struct {
	listingv1.UnimplementedListingServiceServer
	listingv1.UnimplementedListingInternalServiceServer

	svc *service.Service
	log *slog.Logger
}

// New returns a Handler that calls svc.
func New(svc *service.Service, log *slog.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

// CreateListing puts an item up for sale. The seller is whoever the token
// says is calling, never a field in the request.
func (h *Handler) CreateListing(ctx context.Context, req *listingv1.CreateListingRequest) (*listingv1.CreateListingResponse, error) {
	caller, ok := authn.FromContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no caller in context")
	}
	l, err := h.svc.CreateListing(ctx, caller.UserID, service.NewListing{
		Title:       req.GetTitle(),
		Description: req.GetDescription(),
		Category:    req.GetCategory(),
		PriceJPY:    req.GetPriceJpy(),
	})
	if err != nil {
		return nil, h.toStatus(err)
	}
	return &listingv1.CreateListingResponse{Listing: toProto(l)}, nil
}

// GetListing returns one listing.
func (h *Handler) GetListing(ctx context.Context, req *listingv1.GetListingRequest) (*listingv1.GetListingResponse, error) {
	l, err := h.svc.GetListing(ctx, req.GetListingId())
	if err != nil {
		return nil, h.toStatus(err)
	}
	return &listingv1.GetListingResponse{Listing: toProto(l)}, nil
}

// ListListings returns one page of listings, newest first.
func (h *Handler) ListListings(ctx context.Context, req *listingv1.ListListingsRequest) (*listingv1.ListListingsResponse, error) {
	listings, next, err := h.svc.ListListings(ctx, int(req.GetPageSize()), req.GetPageToken())
	if err != nil {
		return nil, h.toStatus(err)
	}
	resp := &listingv1.ListListingsResponse{NextPageToken: next}
	for _, l := range listings {
		resp.Listings = append(resp.Listings, toProto(l))
	}
	return resp, nil
}

// ReserveListing is called by order-svc when a buyer places an order.
func (h *Handler) ReserveListing(ctx context.Context, req *listingv1.ReserveListingRequest) (*listingv1.ReserveListingResponse, error) {
	r, err := h.svc.ReserveListing(ctx, req.GetListingId(), req.GetOrderId())
	if err != nil {
		return nil, h.toStatus(err)
	}
	return &listingv1.ReserveListingResponse{PriceJpy: r.PriceJPY, SellerId: r.SellerID, Category: r.Category}, nil
}

// toStatus maps service errors to gRPC codes, all in one place. Anything
// unexpected is logged here and returned as a plain "internal error", so
// database details never reach the caller.
func (h *Handler) toStatus(err error) error {
	switch {
	case errors.Is(err, service.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, service.ErrNotOnSale):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, service.ErrInvalidInput):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "deadline exceeded")
	default:
		h.log.Error("internal error", "err", err)
		return status.Error(codes.Internal, "internal error")
	}
}

// statusToProto maps listings.status to the Protobuf enum.
var statusToProto = map[string]listingv1.ListingStatus{
	service.StatusOnSale:   listingv1.ListingStatus_LISTING_STATUS_ON_SALE,
	service.StatusReserved: listingv1.ListingStatus_LISTING_STATUS_RESERVED,
	service.StatusSold:     listingv1.ListingStatus_LISTING_STATUS_SOLD,
}

// toProto converts a service Listing into its Protobuf message.
func toProto(l service.Listing) *listingv1.Listing {
	return &listingv1.Listing{
		Id:          l.ID,
		SellerId:    l.SellerID,
		Title:       l.Title,
		Description: l.Description,
		Category:    l.Category,
		PriceJpy:    l.PriceJPY,
		Status:      statusToProto[l.Status],
		CreatedAt:   timestamppb.New(l.CreatedAt),
		UpdatedAt:   timestamppb.New(l.UpdatedAt),
	}
}
