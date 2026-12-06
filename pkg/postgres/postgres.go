// Package postgres opens a service's connection pool and migrates its
// database at startup.
package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" driver for sql.Open
	"github.com/pressly/goose/v3"
)

// Open connects to the database at databaseURL, checks that the connection
// works, and runs any migrations in migrations that haven't run yet.
//
// The caller owns the pool it returns and must Close it at shutdown.
func Open(ctx context.Context, databaseURL string, migrations fs.FS) (*pgxpool.Pool, error) {
	// 1. Create the pool. This doesn't connect yet: it only reads the URL.
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	// 2. Ping makes the first real connection, so a wrong URL or password
	// fails here, at startup, instead of on the first request.
	if err := pool.Ping(ctx); err != nil {
		pool.Close() // the pool exists now, so close it before giving up
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	// 3 and 4. Bring the tables up to date.
	if err := migrate(ctx, databaseURL, migrations); err != nil {
		pool.Close()
		return nil, err
	}

	// 5. The caller keeps the pool until the service stops.
	return pool, nil
}

// migrate runs every migration that hasn't run yet. goose only works with
// database/sql, so it gets its own short-lived connection.
func migrate(ctx context.Context, databaseURL string, migrations fs.FS) error {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return fmt.Errorf("open migration connection: %w", err)
	}
	// Close db when migrate returns: it's only needed for the migrations.
	// If closing fails there's nothing useful to do, so the error is
	// ignored on purpose with _ =.
	defer func() { _ = db.Close() }()

	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations)
	if err != nil {
		return fmt.Errorf("load migrations: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}
	return nil
}
