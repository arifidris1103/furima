// Command fakepsp is a stand-in card processor for Furima. It behaves like a
// real payment provider (charges, idempotency keys, signed webhooks), but it
// can be told to misbehave, which is what the failure tests need. Real PSP
// sandboxes don't let you do that.
//
// Chaos flags (environment variables):
//
//	TIMEOUT_RATE            share of POST /charges that hang until the client gives up (0 to 1)
//	FAIL_RATE               share of charges that end in charge.failed
//	DUPLICATE_WEBHOOK_RATE  share of webhooks sent twice
//	WEBHOOK_DELAY_MAX       random delay before each webhook, e.g. 30s
//	DOWN                    true makes every request return 503
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

type chaos struct {
	TimeoutRate          float64
	FailRate             float64
	DuplicateWebhookRate float64
	WebhookDelayMax      time.Duration
	Down                 bool
}

type config struct {
	Addr          string
	WebhookURL    string // payment-svc's POST /webhooks/psp
	WebhookSecret string // HMAC-SHA256 key for the PSP-Signature header
	Chaos         chaos
}

func loadConfig() (config, error) {
	var c config
	var err error
	c.Addr = getenv("ADDR", ":8090")
	c.WebhookURL = getenv("WEBHOOK_URL", "http://localhost:8081/webhooks/psp")
	c.WebhookSecret = getenv("WEBHOOK_SECRET", "dev-webhook-secret")
	if c.Chaos.TimeoutRate, err = rate("TIMEOUT_RATE"); err != nil {
		return c, err
	}
	if c.Chaos.FailRate, err = rate("FAIL_RATE"); err != nil {
		return c, err
	}
	if c.Chaos.DuplicateWebhookRate, err = rate("DUPLICATE_WEBHOOK_RATE"); err != nil {
		return c, err
	}
	if c.Chaos.WebhookDelayMax, err = time.ParseDuration(getenv("WEBHOOK_DELAY_MAX", "0s")); err != nil {
		return c, fmt.Errorf("WEBHOOK_DELAY_MAX: %w", err)
	}
	if c.Chaos.Down, err = strconv.ParseBool(getenv("DOWN", "false")); err != nil {
		return c, fmt.Errorf("DOWN: %w", err)
	}
	return c, nil
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := loadConfig()
	if err != nil {
		log.Error("bad config", "err", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	// TODO(week 3): replace notImplemented with real handlers.
	//
	// POST /charges with an Idempotency-Key header and {"amount_jpy": 1800}:
	// the same key always returns the same charge, never a second one.
	// Reply 202 with {"id": "...", "status": "pending"}, then settle the
	// charge in a goroutine and send a webhook:
	//   - roll FailRate for charge.failed, otherwise charge.succeeded
	//   - wait a random delay up to WebhookDelayMax
	//   - sign the body: hex(HMAC-SHA256(WebhookSecret, body)) in PSP-Signature
	//   - roll DuplicateWebhookRate to send it twice
	// Roll TimeoutRate before replying at all: sleep past the client's
	// timeout, but still create the charge, which is the nasty case.
	// Wrap the whole mux so Down returns 503 for everything.
	// Keep charges in a map guarded by a sync.Mutex.
	mux.HandleFunc("POST /charges", notImplemented)
	mux.HandleFunc("GET /charges/{id}", notImplemented)
	mux.HandleFunc("POST /charges/{id}/cancel", notImplemented)
	mux.HandleFunc("POST /charges/{id}/refunds", notImplemented)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Error("shutdown", "err", err)
		}
	}()

	log.Info("fake PSP listening", "addr", cfg.Addr, "webhook_url", cfg.WebhookURL,
		"timeout_rate", cfg.Chaos.TimeoutRate, "fail_rate", cfg.Chaos.FailRate,
		"duplicate_webhook_rate", cfg.Chaos.DuplicateWebhookRate,
		"webhook_delay_max", cfg.Chaos.WebhookDelayMax.String(), "down", cfg.Chaos.Down)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error("serve", "err", err)
		os.Exit(1)
	}
}

func notImplemented(w http.ResponseWriter, _ *http.Request) {
	http.Error(w, "not implemented yet", http.StatusNotImplemented)
}

// rate reads a probability from 0 to 1 from the environment (default 0).
func rate(key string) (float64, error) {
	v, err := strconv.ParseFloat(getenv(key, "0"), 64)
	if err != nil || v < 0 || v > 1 {
		return 0, fmt.Errorf("%s must be a number from 0 to 1", key)
	}
	return v, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
