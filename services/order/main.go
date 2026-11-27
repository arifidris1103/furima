// Command order-svc owns Furima's orders and runs checkout.
//
// main.go only wires things together: configuration, the Postgres pool and
// migrations, the gRPC server, the clients for listing-svc and payment-svc,
// the outbox relay, the event consumer, the sweeper and graceful shutdown.
// Business rules live in internal/service.
package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/arifidris1103/furima/services/order/internal/sweeper"
)

// migrations are compiled into the binary, so the service can migrate
// order_db at startup with nothing next to it on disk.
//
//go:embed migrations/*.sql
var migrations embed.FS

type config struct {
	GRPCAddr       string // gRPC server address
	MetricsAddr    string // Prometheus scrapes /metrics here
	DatabaseURL    string // order_db
	NATSURL        string
	ListingAddr    string        // listing-svc, for ReserveListing
	PaymentAddr    string        // payment-svc, for CreatePayment and CancelPayment
	SweepInterval  time.Duration // how often the sweeper runs
	PaymentTimeout time.Duration // how long an order may wait for its payment
	OTLPEndpoint   string        // where traces go (Jaeger)
	JWTSecret      string        // checks callers' dev JWTs
}

func loadConfig() (config, error) {
	sweepInterval, err := time.ParseDuration(getenv("SWEEP_INTERVAL", sweeper.Interval.String()))
	if err != nil {
		return config{}, fmt.Errorf("SWEEP_INTERVAL: %w", err)
	}
	paymentTimeout, err := time.ParseDuration(getenv("PAYMENT_TIMEOUT", sweeper.Timeout.String()))
	if err != nil {
		return config{}, fmt.Errorf("PAYMENT_TIMEOUT: %w", err)
	}
	return config{
		GRPCAddr:       getenv("GRPC_ADDR", ":9092"),
		MetricsAddr:    getenv("METRICS_ADDR", ":9102"),
		DatabaseURL:    getenv("DATABASE_URL", "postgres://order_svc:order@localhost:5432/order_db?sslmode=disable"),
		NATSURL:        getenv("NATS_URL", "nats://localhost:4222"),
		ListingAddr:    getenv("LISTING_ADDR", "localhost:9091"),
		PaymentAddr:    getenv("PAYMENT_ADDR", "localhost:9093"),
		SweepInterval:  sweepInterval,
		PaymentTimeout: paymentTimeout,
		OTLPEndpoint:   getenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://localhost:4317"),
		JWTSecret:      getenv("JWT_SECRET", "dev-jwt-secret"),
	}, nil
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := loadConfig()
	if err != nil {
		log.Error("bad config", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		log.Error("read embedded migrations", "err", err)
		os.Exit(1)
	}
	log.Info("order-svc starting", "grpc_addr", cfg.GRPCAddr, "migrations", len(files),
		"sweep_interval", cfg.SweepInterval.String(), "payment_timeout", cfg.PaymentTimeout.String())

	// TODO(week 2): open a pgx pool for cfg.DatabaseURL and run the embedded
	// migrations with goose (see pkg/postgres).
	//
	// TODO(week 2): dial listing-svc (cfg.ListingAddr) with internal/client,
	// and payment-svc (cfg.PaymentAddr) from week 3.
	//
	// TODO(week 2): listen on cfg.GRPCAddr and register orderv1.OrderService
	// from internal/handler behind pkg/authn's interceptor, plus the gRPC
	// health service.
	//
	// TODO(week 3): start the sweeper with cfg.SweepInterval and cfg.PaymentTimeout.
	//
	// TODO(week 4): start the outbox relay and internal/consumer for
	// payment.succeeded and payment.failed.
	//
	// TODO(week 5): pkg/telemetry for traces, and /metrics on cfg.MetricsAddr.

	<-ctx.Done()
	log.Info("order-svc shutting down")
	// TODO(week 2): grpcServer.GracefulStop(), stop the background loops,
	// then close the pool.
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
