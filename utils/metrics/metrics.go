package metrics

import (
	"log/slog"

	"go.opentelemetry.io/otel/metric"
)

type Metrics struct {
	Meter       metric.Meter
	Instruments Instruments
}

func NewMetrics(meter metric.Meter, logger slog.Logger) *Metrics {
	instruments := initInstruments(meter, logger)
	return &Metrics{
		Meter:       meter,
		Instruments: *instruments,
	}
}
