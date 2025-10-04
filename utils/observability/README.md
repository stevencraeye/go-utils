# Observability Utilities

This package provides helpers for setting up OpenTelemetry observability in Go applications.  
It configures metrics, traces, and logs providers using environment variables and supports context propagation.

## Features

- **Config Loader**: Reads configuration from environment variables for all providers.
- **Resource Setup**: Creates OpenTelemetry resource describing the service.
- **Metrics Provider**: Sets up MeterProvider and OTLP exporter for metrics.
- **Tracing Provider**: Sets up TracerProvider and OTLP exporter for traces.
- **Logger Provider**: Sets up LoggerProvider and OTLP exporter for logs.
- **Propagator**: Configures context propagation for distributed tracing.
- **Unified Setup**: Initializes all providers and returns a shutdown function.

## Usage

```go
import (
    "context"
    "your/module/utils/observability"
)

ctx := context.Background()
providers, shutdown, err := observability.Setup(ctx)
if err != nil {
    panic(err)
}
defer shutdown(ctx)

// Use providers.MeterProvider, providers.TracerProvider, providers.LoggerProvider as needed.
```

## Notes

- Configuration is read from environment variables (see `config.go` for details).
- The shutdown function cleans up all providers and should be called on application exit.