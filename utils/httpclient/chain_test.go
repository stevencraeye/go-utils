package httpclient

import (
	"net/http"
	"testing"
)

type testRoundTrip struct {
	name  string
	next  http.RoundTripper
	calls *[]string
}

func wrap(name string, calls *[]string) RT {
	return func(next http.RoundTripper) http.RoundTripper {
		return &testRoundTrip{name: name, next: next, calls: calls}
	}
}

func (t *testRoundTrip) RoundTrip(req *http.Request) (*http.Response, error) {
	*t.calls = append(*t.calls, t.name)
	resp, err := t.next.RoundTrip(req)
	return resp, err
}

func TestChain_ApplysRoundTrippersInOrder(t *testing.T) {
	var calls []string
	base := http.DefaultTransport
	rt := Chain(base,
		wrap("A", &calls),
		wrap("B", &calls),
		wrap("C", &calls),
	)

	req, _ := http.NewRequest("GET", "http://testy.test", nil)
	_, _ = rt.RoundTrip(req)

	expected := []string{"A", "B", "C"}
	if len(calls) != len(expected) {
		t.Fatalf("Expected %d calls, got %d", len(expected), len(calls))
	}
	for i, call := range calls {
		if call != expected[i] {
			t.Errorf("Expected call %d to be %s, got %s", i, expected[i], call)
		}
	}
}

func TestChain_UsesDefaultTransportWhenNil(t *testing.T) {
	rt := Chain(nil)
	if rt == nil {
		t.Fatal("Expected default transport when nil base round tripper provided")
	}
}
