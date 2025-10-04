package observability

import (
	"context"
	"time"

	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
)

// NewMeterProvider creates and configures an OpenTelemetry MeterProvider.
// It sets up the OTLP HTTP exporter and periodic reader for metrics.
func NewMeterProvider(ctx context.Context, resource *resource.Resource, cfg Config) (*metric.MeterProvider, error) {
	exporter, err := otlpmetrichttp.New(ctx, otlpmetrichttp.WithEndpointURL(cfg.Metrics.Endpoint))
	if err != nil {
		return nil, err
	}
	interval := time.Duration(cfg.Metrics.ExportIntervalSeconds) * time.Second
	reader := metric.NewPeriodicReader(exporter, metric.WithInterval(interval))
	provider := metric.NewMeterProvider(
		metric.WithReader(reader),
		metric.WithResource(resource),
	)
	return provider, nil
}
