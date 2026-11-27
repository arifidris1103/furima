// Package postgres opens a service's connection pool and migrates its
// database at startup.
package postgres

// TODO(week 1): Open(ctx, databaseURL string, migrations fs.FS) (*pgxpool.Pool, error)
//
//  1. pgxpool.New, then Ping, so a wrong URL fails at startup rather than
//     on the first request.
//  2. Run the embedded migrations with goose (github.com/pressly/goose/v3):
//     goose.NewProvider(goose.DialectPostgres, db, migrations), then Up.
//     Keep the migrations inside each service, because each service owns
//     its own database.
