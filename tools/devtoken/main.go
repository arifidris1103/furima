// Command devtoken signs development JWTs for Furima's seed users, so the
// CLI, grpcurl and k6 can call the services. `make tokens` runs it.
//
// Dev only: the tokens are HS256-signed with JWT_SECRET, the same secret
// every service's authn interceptor checks. Real login is out of scope.
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// seedUser is one dev account.
type seedUser struct {
	id        string
	role      string
	createdAt time.Time // account age feeds the "new account, big spend" fraud rule
}

func main() {
	out := flag.String("out", ".furima/tokens.json", "file to write the tokens to")
	ttl := flag.Duration("ttl", 30*24*time.Hour, "how long the tokens stay valid")
	flag.Parse()

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-jwt-secret" // the same default as deploy/compose.yaml
	}

	now := time.Now()
	users := []seedUser{
		{id: "alice", role: "user", createdAt: now.AddDate(-1, 0, 0)},
		{id: "bob", role: "user", createdAt: now.AddDate(-1, 0, 0)},
		{id: "carol", role: "user", createdAt: now.Add(-2 * time.Hour)}, // a brand-new account
		{id: "admin", role: "admin", createdAt: now.AddDate(-1, 0, 0)},
	}

	tokens := make(map[string]string, len(users))
	for _, u := range users {
		token, err := sign([]byte(secret), map[string]any{
			"sub":        u.id,
			"role":       u.role,
			"created_at": u.createdAt.Unix(),
			"iat":        now.Unix(),
			"exp":        now.Add(*ttl).Unix(),
		})
		if err != nil {
			fail(err)
		}
		tokens[u.id] = token
	}

	if err := writeJSON(*out, tokens); err != nil {
		fail(err)
	}
	fmt.Printf("wrote %d dev tokens to %s\n", len(tokens), *out)
}

// sign returns an HS256 JWT:
// base64url(header) + "." + base64url(claims) + "." + base64url(HMAC-SHA256 of the first two parts).
func sign(secret []byte, claims map[string]any) (string, error) {
	header, err := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding
	unsigned := enc.EncodeToString(header) + "." + enc.EncodeToString(payload)
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(unsigned))
	return unsigned + "." + enc.EncodeToString(mac.Sum(nil)), nil
}

// writeJSON writes v to path, readable only by the owner, because it holds tokens.
func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o600)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "devtoken:", err)
	os.Exit(1)
}
