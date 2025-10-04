package logging

import (
	"log/slog"
	"os"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel/sdk/log"
)

func New(scope string, lp *log.LoggerProvider) *slog.Logger {
	if lp != nil {
		return slog.New(otelslog.NewHandler(
			scope,
			otelslog.WithLoggerProvider(lp),
			otelslog.WithSource(true),
		))
	}
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
}
