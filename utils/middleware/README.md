# Middleware

This package provides composable HTTP middleware utilities for Go web servers.  
It is designed to be used with standard `net/http` handlers and supports context enrichment, metrics, and tracing.

## Features

- **Chain**: Compose multiple middlewares into a single handler.
- **WithRoute**: Attach route information to the request context for downstream use.
- **Context Utilities**: Store and retrieve route information from context.
- **Metrics Middleware**: Record request count and duration using OpenTelemetry.
- **Tracing Middleware**: Create spans for each request and set attributes/status using OpenTelemetry.
- **JWT Middleware**: (stub) Placeholder for JWT authentication.

## Usage

```go
import (
    "net/http"
    "go.opentelemetry.io/otel/metric"
    "go.opentelemetry.io/otel/trace"
    "your/module/utils/middleware"
)

meter := ... // obtain OpenTelemetry Meter
tracer := ... // obtain OpenTelemetry Tracer

metricsMw, _ := middleware.NewMetricsMiddleware(meter)
tracingMw := middleware.NewTracingMiddleware(tracer)

handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("hello"))
})

chained := middleware.Chain(handler,
    middleware.WithRoute("/hello"),
    metricsMw,
    tracingMw,
)

http.Handle("/hello", chained)
```

## Notes

- Route information is stored in the request context and can be used by metrics/tracing/logging middlewares.
