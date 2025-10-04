package middleware

import (
	"net/http"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// TracingOption allows customization of tracing middleware.
// tracingConfig holds extra attributes for tracing.
type TracingOption func(*tracingConfig)
type tracingConfig struct{ Attrs []attribute.KeyValue }

// WithTracingAttrs adds custom attributes to the tracing middleware.
func WithTracingAttrs(attrs ...attribute.KeyValue) TracingOption {
	return func(cfg *tracingConfig) {
		cfg.Attrs = append(cfg.Attrs, attrs...)
	}
}

// tracingMiddleware holds the tracer and attributes for spans.
type tracingMiddleware struct {
	tr   trace.Tracer
	attr []attribute.KeyValue
}

// NewTracingMiddleware creates a middleware that starts a span for each request.
// It uses the provided Tracer and applies any options.
func NewTracingMiddleware(tr trace.Tracer, opts ...TracingOption) Middleware {
	cfg := &tracingConfig{}
	for _, opt := range opts {
		opt(cfg)
	}

	mw := &tracingMiddleware{
		tr:   tr,
		attr: cfg.Attrs,
	}
	return mw.handle
}

// handle starts a span for each HTTP request, sets attributes, and status.
// It wraps the next handler and ends the span after the response is written.
func (mw *tracingMiddleware) handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		route, _ := routeFromContext(r.Context())
		spanName := r.Method + " " + prefer(route, r.URL.Path)

		ctx, span := mw.tr.Start(r.Context(), spanName, trace.WithSpanKind(trace.SpanKindServer))
		defer span.End()

		rec := &rwRecorder{ResponseWriter: rw}
		next.ServeHTTP(rec, r.WithContext(ctx))

		attrs := []attribute.KeyValue{
			attribute.String("http.server.request.method", r.Method),
			attribute.Int("http.server.response.status_code", rec.status),
			attribute.String("url.path", r.URL.Path),
		}
		attrs = append(attrs, mw.attr...)
		span.SetAttributes(attrs...)

		if rec.status >= 500 {
			span.SetStatus(codes.Error, "server error")
		} else {
			span.SetStatus(codes.Ok, "")
		}
	})
}

// prefer returns the first non-empty string, used for span naming.
func prefer(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
