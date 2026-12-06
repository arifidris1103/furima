// Command listing-svc owns Furima's items for sale.
//
// main.go only wires things together: configuration, the Postgres pool and
// migrations, the gRPC server, the event consumer and graceful shutdown.
// Business rules live in internal/service.
package main

import (
	"context"
	"embed"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/arifidris1103/furima/pkg/postgres"
)

// migrations are compiled into the binary, so the service can migrate
// listing_db at startup with nothing next to it on disk.
//
//go:embed migrations/*.sql
var migrations embed.FS

type config struct {
	GRPCAddr     string // gRPC server address
	MetricsAddr  string // Prometheus scrapes /metrics here
	DatabaseURL  string // listing_db
	NATSURL      string
	OTLPEndpoint string // where traces go (Jaeger)
	JWTSecret    string // checks callers' dev JWTs
}

func loadConfig() config {
	return config{
		GRPCAddr:     getenv("GRPC_ADDR", ":9091"),
		MetricsAddr:  getenv("METRICS_ADDR", ":9101"),
		DatabaseURL:  getenv("DATABASE_URL", "postgres://listing_svc:listing@localhost:5432/listing_db?sslmode=disable"),
		NATSURL:      getenv("NATS_URL", "nats://localhost:4222"),
		OTLPEndpoint: getenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://localhost:4317"),
		JWTSecret:    getenv("JWT_SECRET", "dev-jwt-secret"),
	}
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg := loadConfig()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		log.Error("read embedded migrations", "err", err)
		os.Exit(1)
	}
	log.Info("listing-svc starting", "grpc_addr", cfg.GRPCAddr, "migrations", len(files))

	// Open listing_db and bring its tables up to date. goose looks for .sql
	// files at the top level of the FS it gets, and the embedded files sit
	// inside migrations/, so give it that folder.
	migrationsDir, err := fs.Sub(migrations, "migrations")
	if err != nil {
		log.Error("find embedded migrations", "err", err)
		os.Exit(1)
	}
	pool, err := postgres.Open(ctx, cfg.DatabaseURL, migrationsDir)
	if err != nil {
		log.Error("open database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()
	log.Info("database ready")
	//
	// TODO(week 1): listen on cfg.GRPCAddr and register, from internal/handler:
	//   - listingv1.ListingService, behind pkg/authn's interceptor
	//   - listingv1.ListingInternalService
	//   - the gRPC health service, so Kubernetes' readiness probe works
	//
	// TODO(week 4): start internal/consumer for order.paid and order.cancelled.
	//
	// TODO(week 5): pkg/telemetry for traces, and /metrics on cfg.MetricsAddr.

	<-ctx.Done()
	log.Info("listing-svc shutting down")
	// TODO(week 1): grpcServer.GracefulStop(), then close the pool.
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
