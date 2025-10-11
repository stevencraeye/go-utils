package httpclient

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

type memExporter struct {
	spans []sdktrace.ReadOnlySpan
}

func (m *memExporter) ExportSpans(_ context.Context, spans []sdktrace.ReadOnlySpan) error {
	m.spans = append(m.spans, spans...)
	return nil
}

func (m *memExporter) Shutdown(_ context.Context) error {
	return nil
}

func setupTracer(t *testing.T) (*memExporter, *sdktrace.TracerProvider) {
	t.Helper()
	exporter := &memExporter{}
	traceProvider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
	)
	return exporter, traceProvider
}

func onlySpan(t *testing.T, exporter *memExporter) sdktrace.ReadOnlySpan {
	t.Helper()
	if len(exporter.spans) != 1 {
		t.Fatalf("expected exactly one span, got %d", len(exporter.spans))
	}
	return exporter.spans[0]
}

func hasKey(attrs []attribute.KeyValue, key string) bool {
	for _, attr := range attrs {
		if string(attr.Key) == key {
			return true
		}
	}
	return false
}

func TestTracingRT_SetsAttrsAndOkStatusOnSuccess(t *testing.T) {
	// 1. setup in-memory trace exporter and provider for opentelemetry
	exporter, traceProvider := setupTracer(t)
	// ensure shutdown of the provider at end of the test
	defer traceProvider.Shutdown(context.Background())

	// 2. setup a test HTTP server that always responds 200 OK
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer testServer.Close()

	// 3. get tracer from tracer provider and
	// create a tracing RoundTripper with the test tracer
	tracer := traceProvider.Tracer("test-tracer")
	rt := TracingRT(tracer, "TestClient", "TestMethod", true)(http.DefaultTransport)

	// 4. make a request using the tracing RoundTripper
	req, _ := http.NewRequest("GET", testServer.URL, nil)
	_, err := rt.RoundTrip(req)
	if err != nil {
		t.Fatalf("RoundTrip failed: %v", err)
	}

	// Force flush to ensure spans are exported
	_ = traceProvider.ForceFlush(context.Background())

	// 5. Retrieves the single exported span from the in-memory exporter.
	// Fails the test if there isn’t exactly one span.
	span := onlySpan(t, exporter)

	// 6. Assert that the span has the expected name, kind, attributes, and status.
	if span.Name() != "TestClient.TestMethod" {
		t.Errorf("expected span name 'TestClient.TestMethod', got '%s'", span.Name())
	}
	if span.SpanKind() != trace.SpanKindClient {
		t.Errorf("expected span kind Client, got %v", span.SpanKind())
	}
	attrs := span.Attributes()
	expectedAttrKeys := []string{
		"http.client.name",
		"http.client.request.method",
		"http.client.request.url",
		"http.client.response.status_code",
	}
	for _, key := range expectedAttrKeys {
		if !hasKey(attrs, key) {
			t.Errorf("span missing expected attribute: %s, got %v", key, attrs)
		}
	}
	if span.Status().Code != codes.Ok {
		t.Errorf("expected span status code Ok, got %v", span.Status().Code)
	}
}

func TestTracingRT_SetsErrorStatusOn5xx(t *testing.T) {
	exporter, traceProvider := setupTracer(t)
	defer traceProvider.Shutdown(context.Background())

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()

	tracer := traceProvider.Tracer("test-tracer")
	rt := TracingRT(tracer, "TestClient", "TestMethod", true)(http.DefaultTransport)

	req, _ := http.NewRequest("GET", ts.URL, nil)
	_, _ = rt.RoundTrip(req)

	// Force flush to ensure spans are exported
	_ = traceProvider.ForceFlush(context.Background())

	span := onlySpan(t, exporter)
	if span.Status().Code != codes.Error {
		t.Errorf("expected span status code Error, got %v", span.Status().Code)
	}
}
