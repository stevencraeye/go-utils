# httpclient

Tiny helpers to instrument outgoing HTTP calls in Go using OpenTelemetry.
You get:

- Metrics for `http.client.*` (request count + duration)
- Tracing client spans (optional trace-context propagation)
- A small Chain utility to stack multiple wrappers on one `http.Client`

This complements your inbound server middleware: inbound = `http.server.*`, outbound = `http.client.*`.

## Why?

When your service calls a downstream (e.g. Strava), you want to know:

- how long the external hop took (and how often it fails),
- which downstream was called,
- to stitch traces across services (when talking to trusted/internal services).

Server middleware can’t see outbound calls; the idiomatic hook is `http.RoundTripper`.

## What's inside

What’s inside

- chain.go — compose multiple RoundTrippers.
- tracing.go — creates client spans; optional header propagation (bool).
- metrics.go — records client request count and duration per call.

All wrappers are side-effect free: they don’t create providers/exporters. You inject a `trace.Tracer` and `metric.Meter` from your own `observability` setup.

## Quick start

```go
import (
  "net/http"
  "your-app/internal/httpclient"
  "go.opentelemetry.io/otel"
)

// Build once at startup
meter  := otel.Meter("dummy-api")
tracer := otel.Tracer("dummy-api/httpclient")

// Compose outbound transport for Strava (no propagation to 3rd party)
transport := httpclient.Chain(
  http.DefaultTransport,
  httpclient.MetricsRT(meter, "strava", "GetAthlete"),
  httpclient.TracingRT(tracer, "strava", "GetAthlete", /*propagate=*/false),
)

strava := &http.Client{Transport: transport}

// Use anywhere
req, _ := http.NewRequest("GET", "https://www.strava.com/api/v3/athlete", nil)
req.Header.Set("Authorization", "Bearer "+token)
resp, err := strava.Do(req)
```

## How chaining works

```go
// Chain(base, A, B) => A(B(base))
rt := httpclient.Chain(
  http.DefaultTransport,
  httpclient.MetricsRT(meter, "payments", "Charge"),
  httpclient.TracingRT(tracer, "payments", "Charge", true), // propagate to trusted internal svc
)
client := &http.Client{Transport: rt}

// Each wrapper sees the request/response and can add metrics/spans before calling the next.
```

## Example

```go
strava := &http.Client{
  Transport: httpclient.Chain(
    http.DefaultTransport,
    httpclient.MetricsRT(meter, "strava", "GetAthlete"),
    httpclient.TracingRT(tracer, "strava", "GetAthlete", false), // external → no propagation
  ),
}
```
