package logging

import (
	"log/slog"
	"testing"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel/sdk/log"
)

func TestNew_WitLoggerProvider(t *testing.T) {
	lp := log.NewLoggerProvider()

	logger := New("test-scope", lp)

	if logger == nil {
		t.Fatalf("Expected non-nil logger, got nil")
	}

	handler := logger.Handler()
	if _, ok := handler.(*otelslog.Handler); !ok {
		t.Fatalf("Expected Otelslog Handler, got %T", handler)
	}
}

func TestNew_WithoutLoggerProvider(t *testing.T) {
	logger := New("test-scope", nil)

	if logger == nil {
		t.Fatalf("Expected non-nil logger, got nil")
	}

	handler := logger.Handler()
	if _, ok := handler.(*slog.TextHandler); !ok {
		t.Fatalf("Expected TextHandler, got %T", handler)
	}
}
