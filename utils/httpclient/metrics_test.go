package httpclient

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric/noop"
)

func TestStatusFrom(t *testing.T) {
	if got := statusFrom(nil, nil); got != 0 {
		t.Errorf("statusFrom(nil, nil) = %d; want 0", got)
	}
	if got := statusFrom(&http.Response{StatusCode: 200}, nil); got != 200 {
		t.Errorf("statusFrom(200, nil) = %d; want 200", got)
	}
	if got := statusFrom(nil, http.ErrServerClosed); got != 0 {
		t.Errorf("statusFrom(nil, err) = %d; want 0", got)
	}
}

func TestClientAttrs_Success(t *testing.T) {
	attrs := clientAttrs("my-client", "GET", 200, nil)
	want := map[attribute.Key]bool{
		"http.client.name":                 true,
		"http.client.request.method":       true,
		"http.client.response.status_code": true,
		"http.client.response.error.type":  false,
	}
	got := map[attribute.Key]bool{}
	for _, attr := range attrs {
		got[attr.Key] = true
	}
	for k := range want {
		if want[k] && !got[k] {
			t.Errorf("clientAttrs missing key %s", k)
		}
	}
}

func TestClientAttrs_Error(t *testing.T) {
	testError := errors.New("test error")
	attrs := clientAttrs("my-client", "GET", 500, testError)
	want := map[attribute.Key]bool{
		"http.client.name":                 true,
		"http.client.request.method":       true,
		"http.client.response.status_code": true,
		"http.client.response.error.type":  true,
	}
	got := map[attribute.Key]bool{}
	for _, attr := range attrs {
		got[attr.Key] = true
	}
	for k := range want {
		if want[k] && !got[k] {
			t.Errorf("clientAttrs missing key %s", k)
		}
	}
}

func TestMetricRT(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	meter := noop.Meter{}
	rt := MetricsRT(meter, "TestClient", "TestMethod")(http.DefaultTransport)

	req, _ := http.NewRequest("GET", srv.URL, nil)
	resp, err := rt.RoundTrip(req)

	if err != nil {
		t.Fatalf("RoundTrip failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", resp.StatusCode)
	}
}
