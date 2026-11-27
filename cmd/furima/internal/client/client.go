// Package client dials Envoy and attaches the user's JWT to every call.
package client

// TODO(week 2): Dial(addr, token string) (*grpc.ClientConn, error) using
// grpc.NewClient with plaintext credentials (it's a local dev stack), and a
// unary client interceptor that adds "authorization: Bearer <token>" to the
// outgoing metadata. Every command gets its auth from this one place.
