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
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	listingv1 "github.com/arifidris1103/furima/gen/go/furima/listing/v1"
	"github.com/arifidris1103/furima/pkg/authn"
	"github.com/arifidris1103/furima/pkg/postgres"
	"github.com/arifidris1103/furima/services/listing/internal/handler"
	"github.com/arifidris1103/furima/services/listing/internal/service"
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

	log.Info("listing-svc starting", "grpc_addr", cfg.GRPCAddr)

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

	// The gRPC server. Only the public ListingService needs a caller's
	// token. ListingInternalService is for order-svc, and Envoy never routes
	// it, so only services inside the network can reach it.
	publicService := "/" + listingv1.ListingService_ServiceDesc.ServiceName + "/"
	grpcServer := grpc.NewServer(grpc.ChainUnaryInterceptor(
		authn.UnaryServerInterceptor([]byte(cfg.JWTSecret), publicService),
	))
	h := handler.New(service.New(pool), log)
	listingv1.RegisterListingServiceServer(grpcServer, h)
	listingv1.RegisterListingInternalServiceServer(grpcServer, h)

	// Health checks (for Kubernetes and Compose) and reflection (so grpcurl
	// can list the services without the .proto files).
	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(grpcServer, healthServer)
	reflection.Register(grpcServer)

	lis, err := (&net.ListenConfig{}).Listen(ctx, "tcp", cfg.GRPCAddr)
	if err != nil {
		log.Error("listen", "addr", cfg.GRPCAddr, "err", err)
		os.Exit(1)
	}
	go func() {
		log.Info("serving gRPC", "addr", cfg.GRPCAddr)
		if err := grpcServer.Serve(lis); err != nil {
			log.Error("gRPC server stopped", "err", err)
			stop() // shut the whole service down
		}
	}()

	// TODO(week 4): start internal/consumer for order.paid and order.cancelled.
	//
	// TODO(week 5): pkg/telemetry for traces, and /metrics on cfg.MetricsAddr.

	<-ctx.Done() // Ctrl+C, or SIGTERM from Docker or Kubernetes
	log.Info("listing-svc shutting down")
	healthServer.Shutdown()   // report NOT_SERVING, so no new traffic is sent here
	grpcServer.GracefulStop() // finish the calls in progress, refuse new ones
	// The deferred pool.Close() runs last, once no call can use the pool.
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
