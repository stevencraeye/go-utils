package metrics

import (
	"log/slog"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type Instruments struct {
	RequestCounts   metric.Int64Counter
	RequestDuration metric.Float64Histogram
}

func initInstruments(meter metric.Meter, logger slog.Logger) *Instruments {
	var err error

	// todo how to allow configuration of instrument names and attributes
	RequestCounts, err := meter.Int64Counter(
		"requests",
		metric.WithDescription("Total number of requests"),
	)
	if err != nil {
		logger.Error("failed to create requests counter instrument", "error", err)
	}

	RequestDuration, err := meter.Float64Histogram(
		"request.duration",
		metric.WithDescription("Histogram of request durations"),
		metric.WithUnit("ms"),
	)
	if err != nil {
		logger.Error("failed to create request.duration histogram instrument", "error", err)
	}
	return &Instruments{
		RequestCounts:   RequestCounts,
		RequestDuration: RequestDuration,
	}
}

func DBAttrs(method string, dbConnection string, err error) []attribute.KeyValue {
	attrs := []attribute.KeyValue{
		attribute.String("db.method", method),
		attribute.String("db.name", dbConnection),
	}
	if err != nil {
		attrs = append(attrs, attribute.String("db.status", "error"))
	} else {
		attrs = append(attrs, attribute.String("db.status", "ok"))
	}
	return attrs
}
