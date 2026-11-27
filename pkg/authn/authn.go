// Package authn checks the caller's JWT on every gRPC call and puts the
// caller in the request's context.
//
// Tokens are dev tokens from tools/devtoken (`make tokens`), signed with
// HS256 and the shared JWT_SECRET. Real login is out of scope.
package authn

import (
	"context"
	"time"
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

// TODO(week 2): UnaryServerInterceptor(secret []byte) grpc.UnaryServerInterceptor
//
//   - Read AuthorizationHeader from the incoming metadata and strip "Bearer ".
//   - Parse it with github.com/golang-jwt/jwt/v5, allowing only HS256
//     (jwt.WithValidMethods), so a token claiming "alg: none" is rejected.
//   - Missing or invalid token: codes.Unauthenticated.
//   - Skip the gRPC health service, so probes work without a token.
//   - Otherwise call the handler with WithClaims(ctx, claims).
