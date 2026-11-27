// Package telemetry sets up tracing and metrics the same way in every
// service, so one purchase shows up as one trace across all three.
package telemetry

// TODO(week 5): Setup(ctx, serviceName, otlpEndpoint, metricsAddr string) (shutdown func(context.Context) error, err error)
//
//   - Traces: an OTLP gRPC exporter to Jaeger and a TracerProvider with the
//     service name as a resource, plus the W3C TraceContext propagator.
//   - Metrics: the Prometheus exporter, served on metricsAddr at /metrics.
//   - gRPC: otelgrpc.NewServerHandler / NewClientHandler as stats handlers.
//   - Events: write the current traceparent into each outbox row, and start
//     a span from the traceparent header when consuming.
//
// Useful metrics to add: requests by method and code, checkout outcomes,
// outbox lag (oldest unpublished row), the circuit breaker's state, and
// fraud decisions by rule.
