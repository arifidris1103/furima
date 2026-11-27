// Command payment-svc owns Furima's payments: the PSP connection, the
// webhook endpoint, fraud checks and the ledger.
//
// main.go only wires things together: configuration, the Postgres pool and
// migrations, the gRPC server, the webhook HTTP server, the outbox relay,
// the event consumer and graceful shutdown. Business rules live in
// internal/service.
package main

import (
	"context"
	"embed"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

// migrations are compiled into the binary, so the service can migrate
// payment_db at startup with nothing next to it on disk.
//
//go:embed migrations/*.sql
var migrations embed.FS

type config struct {
	GRPCAddr         string // internal gRPC server address
	WebhookAddr      string // HTTP server for POST /webhooks/psp
	MetricsAddr      string // Prometheus scrapes /metrics here
	DatabaseURL      string // payment_db
	NATSURL          string
	PSPURL           string // the fake PSP in development
	PSPWebhookSecret string // checks the PSP's webhook signatures
	OTLPEndpoint     string // where traces go (Jaeger)
	JWTSecret        string // checks callers' dev JWTs
}

func loadConfig() config {
	return config{
		GRPCAddr:         getenv("GRPC_ADDR", ":9093"),
		WebhookAddr:      getenv("WEBHOOK_ADDR", ":8081"),
		MetricsAddr:      getenv("METRICS_ADDR", ":9103"),
		DatabaseURL:      getenv("DATABASE_URL", "postgres://payment_svc:payment@localhost:5432/payment_db?sslmode=disable"),
		NATSURL:          getenv("NATS_URL", "nats://localhost:4222"),
		PSPURL:           getenv("PSP_URL", "http://localhost:8090"),
		PSPWebhookSecret: getenv("PSP_WEBHOOK_SECRET", "dev-webhook-secret"),
		OTLPEndpoint:     getenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://localhost:4317"),
		JWTSecret:        getenv("JWT_SECRET", "dev-jwt-secret"),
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
	log.Info("payment-svc starting", "grpc_addr", cfg.GRPCAddr, "webhook_addr", cfg.WebhookAddr,
		"psp_url", cfg.PSPURL, "migrations", len(files))

	// TODO(week 3): open a pgx pool for cfg.DatabaseURL and run the embedded
	// migrations with goose (see pkg/postgres).
	//
	// TODO(week 3): build the PSP client (internal/psp) for cfg.PSPURL.
	//
	// TODO(week 3): listen on cfg.GRPCAddr and register
	// paymentv1.PaymentInternalService from internal/handler, plus the gRPC
	// health service.
	//
	// TODO(week 3): serve internal/webhook on cfg.WebhookAddr with an
	// http.Server that has timeouts (ReadHeaderTimeout at least).
	//
	// TODO(week 4): start the outbox relay and internal/consumer for
	// order.completed.
	//
	// TODO(week 5): pkg/telemetry for traces, and /metrics on cfg.MetricsAddr.

	<-ctx.Done()
	log.Info("payment-svc shutting down")
	// TODO(week 3): stop both servers gracefully, then close the pool.
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
