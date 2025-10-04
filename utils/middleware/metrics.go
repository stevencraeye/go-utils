package middleware

import (
	"net/http"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// MetricsOption allows customization of metrics middleware.
// metricsConfig holds extra attributes for metrics.
type MetricsOption func(*metricsConfig)
type metricsConfig struct{ Extra []attribute.KeyValue }

// rwRecorder wraps http.ResponseWriter to record status and bytes written.
type rwRecorder struct {
	http.ResponseWriter
	status int
	bytes  int64
}

// metricsMiddleware holds metric instruments for requests and durations.
type metricsMiddleware struct {
	requestCounter  metric.Int64Counter
	requestDuration metric.Float64Histogram
}

// NewMetricsMiddleware creates a middleware that records request count and duration.
// It uses the provided Meter to build instruments and applies any options.
func NewMetricsMiddleware(m metric.Meter, opts ...MetricsOption) (Middleware, error) {
	cfg := &metricsConfig{}
	for _, opt := range opts {
		opt(cfg)
	}

	requestCounter, err := m.Int64Counter(
		"http.server.request.count",
		metric.WithDescription("Total number of HTTP server requests"),
	)
	if err != nil {
		return nil, err
	}

	requestDuration, err := m.Float64Histogram(
		"http.server.request.duration",
		metric.WithDescription("Histogram of HTTP server request duration"),
		metric.WithUnit("ms"),
	)
	if err != nil {
		return nil, err
	}

	mw := &metricsMiddleware{
		requestCounter:  requestCounter,
		requestDuration: requestDuration,
	}

	return mw.handle, nil
}

// handle records metrics for each HTTP request, including method, status, and route.
// It wraps the next handler and records metrics after the response is written.
func (mw *metricsMiddleware) handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rwRec := &rwRecorder{ResponseWriter: rw}
		next.ServeHTTP(rwRec, r)

		attrs := []attribute.KeyValue{
			attribute.String("http.server.request.method", r.Method),
			attribute.Int("http.server.response.status_code", rwRec.status),
		}
		if route, ok := routeFromContext(r.Context()); ok && route != "" {
			attrs = append(attrs, attribute.String("http.server.route", route))
		}

		mw.requestCounter.Add(r.Context(), 1, metric.WithAttributes(attrs...))
		mw.requestDuration.Record(r.Context(), float64(time.Since(start).Milliseconds()), metric.WithAttributes(attrs...))
	})
}
