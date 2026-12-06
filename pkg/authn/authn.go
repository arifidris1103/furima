// Package authn checks the caller's JWT on every gRPC call and puts the
// caller in the request's context.
//
// Tokens are dev tokens from tools/devtoken (`make tokens`), signed with
// HS256 and the shared JWT_SECRET. Real login is out of scope.
package authn

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// AuthorizationHeader is the gRPC metadata key that carries "Bearer <jwt>".
const AuthorizationHeader = "authorization"

// Roles.
const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

// Claims are the fields Furima reads from a token.
type Claims struct {
	UserID    string    // "sub"
	Role      string    // "role": RoleUser or RoleAdmin
	CreatedAt time.Time // "created_at": account creation, for the new-account fraud rule
}

// AccountAge returns how old the caller's account is at now.
func (c Claims) AccountAge(now time.Time) time.Duration {
	return now.Sub(c.CreatedAt)
}

type ctxKey struct{}

// WithClaims returns a copy of ctx that carries c.
func WithClaims(ctx context.Context, c Claims) context.Context {
	return context.WithValue(ctx, ctxKey{}, c)
}

// FromContext returns the caller's claims, if the interceptor set them.
func FromContext(ctx context.Context) (Claims, bool) {
	c, ok := ctx.Value(ctxKey{}).(Claims)
	return c, ok
}

// UnaryServerInterceptor checks the token on calls to the protected services
// and puts the caller's Claims in the context. protected holds service
// prefixes such as "/furima.listing.v1.ListingService/". Calls to anything
// else pass straight through: the gRPC health check, which must work
// without a token, and internal services, which only other services can
// reach because Envoy never routes them.
func UnaryServerInterceptor(secret []byte, protected ...string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if !isProtected(info.FullMethod, protected) {
			return handler(ctx, req)
		}
		claims, err := claimsFromMetadata(ctx, secret)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, err.Error())
		}
		return handler(WithClaims(ctx, claims), req)
	}
}

// isProtected reports whether method (like "/pkg.Service/Method") belongs to
// one of the protected services.
func isProtected(method string, protected []string) bool {
	for _, prefix := range protected {
		if strings.HasPrefix(method, prefix) {
			return true
		}
	}
	return false
}

// claimsFromMetadata reads "authorization: Bearer <jwt>" from the call's
// metadata and checks the token.
func claimsFromMetadata(ctx context.Context, secret []byte) (Claims, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	values := md.Get(AuthorizationHeader)
	if len(values) != 1 {
		return Claims{}, errors.New("missing authorization header")
	}
	token, ok := strings.CutPrefix(values[0], "Bearer ")
	if !ok {
		return Claims{}, errors.New(`authorization header must be "Bearer <token>"`)
	}
	return Parse(secret, token)
}

// tokenClaims is the token's JSON body.
type tokenClaims struct {
	Role      string `json:"role"`
	CreatedAt int64  `json:"created_at"` // Unix seconds
	jwt.RegisteredClaims
}

// Parse checks a token's signature and expiry and returns its claims.
// Only HS256 is accepted, so a token that says "alg": "none" is rejected
// instead of being trusted without a signature.
func Parse(secret []byte, token string) (Claims, error) {
	var tc tokenClaims
	_, err := jwt.ParseWithClaims(token, &tc,
		func(*jwt.Token) (any, error) { return secret, nil },
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return Claims{}, fmt.Errorf("invalid token: %w", err)
	}
	if tc.Subject == "" {
		return Claims{}, errors.New("invalid token: no subject")
	}
	if tc.Role != RoleUser && tc.Role != RoleAdmin {
		return Claims{}, fmt.Errorf("invalid token: unknown role %q", tc.Role)
	}
	return Claims{UserID: tc.Subject, Role: tc.Role, CreatedAt: time.Unix(tc.CreatedAt, 0)}, nil
}
