// Package testdb gives each test its own empty, migrated database, so tests
// run against real Postgres without touching each other's data.
//
// It connects to the Postgres server at TEST_DATABASE_URL (by default the
// Compose one, so run `make infra` first), creates a database with a random
// name, runs the service's migrations in it, and drops it when the test ends.
package testdb

import (
	"context"
	"crypto/rand"
	"io/fs"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arifidris1103/furima/pkg/postgres"
)

// defaultURL is the Compose Postgres, as its admin user.
const defaultURL = "postgres://furima:furima@localhost:5432/postgres?sslmode=disable"

// New returns a pool connected to a fresh database with migrations applied.
// The database is dropped when the test and its subtests finish.
func New(t *testing.T, migrations fs.FS) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()

	adminURL := os.Getenv("TEST_DATABASE_URL")
	if adminURL == "" {
		adminURL = defaultURL
	}

	// A random name, so tests running at the same time never share data.
	name := "test_" + strings.ToLower(rand.Text())
	admin(t, adminURL, "CREATE DATABASE "+name)
	t.Cleanup(func() {
		// FORCE disconnects anything still connected, then drops it.
		admin(t, adminURL, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
	})

	// Same server and user, but the new database.
	u, err := url.Parse(adminURL)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	u.Path = "/" + name

	pool, err := postgres.Open(ctx, u.String(), migrations)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(pool.Close) // cleanups run last-in first-out: this runs before the DROP
	return pool
}

// admin runs one statement on the server as the admin user.
func admin(t *testing.T, adminURL, sql string) {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("connect to test Postgres at %s (is it running? try `make infra`): %v", adminURL, err)
	}
	defer func() { _ = conn.Close(ctx) }()
	if _, err := conn.Exec(ctx, sql); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}
