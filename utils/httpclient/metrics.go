package httpclient

import (
	"net/http"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type metricsRT struct {
	next            http.RoundTripper
	requestCounter  metric.Int64Counter
	requestDuration metric.Float64Histogram
	clientName      string
	clientMethod    string
}

// MetricsRT returns a RoundTripper that records metrics for each HTTP request
func MetricsRT(m metric.Meter, clientName string, clientMethod string) RT {
	requestCounter, _ := m.Int64Counter(
		"http.client.request.count",
		metric.WithDescription("Total number of HTTP client requests"),
	)

	requestDuration, _ := m.Float64Histogram(
		"http.client.request.duration",
		metric.WithDescription("Histogram of HTTP client request durations"),
		metric.WithUnit("ms"),
	)

	return func(next http.RoundTripper) http.RoundTripper {
		if next == nil {
			next = http.DefaultTransport
		}
		return &metricsRT{
			next:            next,
			requestCounter:  requestCounter,
			requestDuration: requestDuration,
			clientName:      clientName,
			clientMethod:    clientMethod,
		}
	}
}

func (rt *metricsRT) RoundTrip(req *http.Request) (*http.Response, error) {
	start := time.Now()
	resp, err := rt.next.RoundTrip(req)
	elapsed := float64(time.Since(start).Milliseconds())

	attrs := clientAttrs(rt.clientName, rt.clientMethod, statusFrom(resp, err), err)
	rt.requestCounter.Add(req.Context(), 1, metric.WithAttributes(attrs...))
	rt.requestDuration.Record(req.Context(), elapsed, metric.WithAttributes(attrs...))
	return resp, err
}

func clientAttrs(clientName string, clientMethod string, status int, err error) []attribute.KeyValue {
	attrs := []attribute.KeyValue{}
	if clientName != "" {
		attrs = append(attrs, attribute.String("http.client.name", clientName))
	}
	if clientMethod != "" {
		attrs = append(attrs, attribute.String("http.client.request.method", clientMethod))
	}
	if status > 0 {
		attrs = append(attrs, attribute.Int("http.client.response.status_code", status))
	}
	if err != nil {
		attrs = append(attrs, attribute.String("http.client.response.error.type", err.Error()))
	}
	return attrs
}

func statusFrom(resp *http.Response, err error) int {
	if err != nil || resp == nil {
		return 0
	}
	return resp.StatusCode
}
