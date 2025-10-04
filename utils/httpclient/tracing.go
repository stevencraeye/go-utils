package httpclient

import (
	"net/http"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

type tracingRT struct {
	next         http.RoundTripper
	tracer       trace.Tracer
	clientName   string
	clientMethod string
	propagate    bool
}

func TracingRT(tracer trace.Tracer, clientName string, clientMethod string, propagate bool) RT {
	return func(next http.RoundTripper) http.RoundTripper {
		if next == nil {
			next = http.DefaultTransport
		}
		return &tracingRT{
			next:         next,
			tracer:       tracer,
			clientName:   clientName,
			clientMethod: clientMethod,
			propagate:    propagate,
		}
	}
}

func (rt *tracingRT) RoundTrip(req *http.Request) (*http.Response, error) {
	// 1. name the span eg. stravaClient.GetAthlete
	spanName := rt.clientName + "." + rt.clientMethod

	// 2. start client span
	ctx, span := rt.tracer.Start(req.Context(), spanName, trace.WithSpanKind(trace.SpanKindClient))
	defer span.End()

	// 3. attach useful attributes
	attrs := []attribute.KeyValue{
		attribute.String("http.client.name", rt.clientName),
		attribute.String("http.client.request.method", rt.clientMethod),
		attribute.String("http.client.request.url", req.URL.String()),
	}
	span.SetAttributes(attrs...)

	// 4. propagate trace context over the wire
	if rt.propagate {
		propagation.TraceContext{}.Inject(ctx, propagation.HeaderCarrier(req.Header))
	}

	// 5. make the request
	resp, err := rt.next.RoundTrip(req)

	// 6. record outcome on the span
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return resp, err
	}
	span.SetAttributes(attribute.Int("http.client.response.status_code", resp.StatusCode))
	if resp.StatusCode >= 500 {
		span.SetStatus(codes.Error, "server error")
	} else {
		span.SetStatus(codes.Ok, "")
	}

	// 7. return results to caller
	return resp, nil
}
