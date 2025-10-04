package observability

import (
	"context"

	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.20.0"
)

// NewResource creates an OpenTelemetry resource describing the service.
// It pulls attributes from environment and adds the service name.
func NewResource(ctx context.Context, cfg Config) (*resource.Resource, error) {
	return resource.New(
		ctx,
		resource.WithFromEnv(), // pull attributes from OTEL_RESOURCE_ATTRIBUTES and OTEL_SERVICE_NAME environment variables
		resource.WithAttributes(
			semconv.ServiceNameKey.String(cfg.Resource.ServiceName),
		),
	)
}
