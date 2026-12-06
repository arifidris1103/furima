package authn_test

import (
	"context"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/arifidris1103/furima/pkg/authn"
)

var secret = []byte("test-secret")

// sign makes a token the way tools/devtoken does.
func sign(t *testing.T, method jwt.SigningMethod, key any, claims jwt.MapClaims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func validClaims() jwt.MapClaims {
	return jwt.MapClaims{
		"sub": "alice", "role": "user",
		"created_at": time.Now().AddDate(-1, 0, 0).Unix(),
		"exp":        time.Now().Add(time.Hour).Unix(),
	}
}

func TestParse(t *testing.T) {
	expired := validClaims()
	expired["exp"] = time.Now().Add(-time.Minute).Unix()

	tests := []struct {
		name    string
		token   string
		wantErr bool
	}{
		{"valid", sign(t, jwt.SigningMethodHS256, secret, validClaims()), false},
		{"wrong secret", sign(t, jwt.SigningMethodHS256, []byte("other"), validClaims()), true},
		{"alg none", sign(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, validClaims()), true},
		{"expired", sign(t, jwt.SigningMethodHS256, secret, expired), true},
		{"garbage", "not.a.token", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := authn.Parse(secret, tt.token)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("got claims %+v, want an error", c)
				}
				return
			}
			if err != nil || c.UserID != "alice" || c.Role != authn.RoleUser {
				t.Fatalf("got %+v, %v; want alice as a user", c, err)
			}
		})
	}
}

func TestInterceptor(t *testing.T) {
	icpt := authn.UnaryServerInterceptor(secret, "/furima.listing.v1.ListingService/")
	handler := func(ctx context.Context, req any) (any, error) {
		c, _ := authn.FromContext(ctx)
		return c.UserID, nil // echo the caller, so the test can see it
	}
	call := func(method, header string) (any, error) {
		ctx := context.Background()
		if header != "" {
			ctx = metadata.NewIncomingContext(ctx, metadata.Pairs(authn.AuthorizationHeader, header))
		}
		return icpt(ctx, nil, &grpc.UnaryServerInfo{FullMethod: method}, handler)
	}
	token := sign(t, jwt.SigningMethodHS256, secret, validClaims())

	if got, err := call("/furima.listing.v1.ListingService/CreateListing", "Bearer "+token); err != nil || got != "alice" {
		t.Errorf("valid token: got %v, %v; want alice", got, err)
	}
	if _, err := call("/furima.listing.v1.ListingService/CreateListing", ""); status.Code(err) != codes.Unauthenticated {
		t.Errorf("no token: got %v, want Unauthenticated", err)
	}
	if _, err := call("/grpc.health.v1.Health/Check", ""); err != nil {
		t.Errorf("health check without a token: got %v, want it to pass", err)
	}
}
