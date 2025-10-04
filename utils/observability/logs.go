package observability

import (
	"context"

	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/resource"
)

// NewLoggerProvider creates and configures an OpenTelemetry LoggerProvider.
// It sets up the OTLP HTTP exporter and batch processor for log records.
func NewLoggerProvider(ctx context.Context, resource *resource.Resource, cfg Config) (*log.LoggerProvider, error) {
	exporter, err := otlploghttp.New(ctx, otlploghttp.WithEndpointURL(cfg.Logs.Endpoint))
	if err != nil {
		return nil, err
	}
	provider := log.NewLoggerProvider(
		log.WithProcessor(log.NewBatchProcessor(exporter)),
		log.WithResource(resource),
	)
	return provider, nil
}
