package observability

import (
	"context"

	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"

	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
)

// NewTracerProvider creates and configures an OpenTelemetry TracerProvider.
// It sets up the OTLP HTTP exporter and batcher for trace spans.
func NewTracerProvider(ctx context.Context, resource *resource.Resource, cfg Config) (*trace.TracerProvider, error) {
	exporter, err := otlptracehttp.New(ctx, otlptracehttp.WithEndpointURL(cfg.Traces.Endpoint))
	if err != nil {
		return nil, err
	}
	provider := trace.NewTracerProvider(
		trace.WithBatcher(exporter),
		trace.WithResource(resource),
	)
	return provider, nil
}
