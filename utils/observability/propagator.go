package observability

import "go.opentelemetry.io/otel/propagation"

// NewPropagator returns a composite propagator for context propagation.
// It combines TraceContext and Baggage propagators for distributed tracing.
func NewPropagator() propagation.TextMapPropagator {
	return propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	)
}
