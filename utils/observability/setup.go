package observability

import (
	"context"
	"errors"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/log/global"
	"go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/trace"
)

// Providers holds references to all OpenTelemetry providers (meter, tracer, logger).
type Providers struct {
	MeterProvider  *metric.MeterProvider
	TracerProvider *trace.TracerProvider
	LoggerProvider *log.LoggerProvider
}

// Setup initializes all observability providers (metrics, traces, logs) based on config.
// It returns the providers, a shutdown function to clean up resources, and any error encountered.
func Setup(ctx context.Context) (
	providers Providers,
	shutdown func(context.Context) error,
	err error,
) {
	cfg := LoadConfig()

	var (
		shutdownFuncs  []func(context.Context) error
		meterProvider  *metric.MeterProvider
		tracerProvider *trace.TracerProvider
		loggerProvider *log.LoggerProvider
	)

	// shutdown calls cleanup functions registered via shutdownFuncs.
	// The errors from the calls are joined.
	// Each registered cleanup will be invoked once.
	shutdown = func(ctx context.Context) error {
		var err error
		for _, fn := range shutdownFuncs {
			err = errors.Join(err, fn(ctx))
		}
		shutdownFuncs = nil
		return err
	}

	// handleErr calls shutdown for cleanup and makes sure that all errors are returned.
	handleErr := func(inErr error) {
		err = errors.Join(inErr, shutdown(ctx))
	}

	// Set up propagator.
	otel.SetTextMapPropagator(NewPropagator())

	// Resource
	res, err := NewResource(ctx, cfg)
	if err != nil {
		handleErr(err)
		return
	}

	// Meter Provider
	if cfg.Metrics.Enable {
		meterProvider, err = NewMeterProvider(ctx, res, cfg)
		if err != nil {
			handleErr(err)
			return
		}
		shutdownFuncs = append(shutdownFuncs, meterProvider.Shutdown)
		otel.SetMeterProvider(meterProvider)
	}

	// Tracer Provider
	if cfg.Traces.Enable {
		tracerProvider, err = NewTracerProvider(ctx, res, cfg)
		if err != nil {
			handleErr(err)
			return
		}
		shutdownFuncs = append(shutdownFuncs, tracerProvider.Shutdown)
		otel.SetTracerProvider(tracerProvider)
	}

	// Logger Provider
	if cfg.Logs.Enable {
		loggerProvider, err = NewLoggerProvider(ctx, res, cfg)
		if err != nil {
			handleErr(err)
			return
		}
		shutdownFuncs = append(shutdownFuncs, loggerProvider.Shutdown)
		global.SetLoggerProvider(loggerProvider)
	}

	providers = Providers{
		MeterProvider:  meterProvider,
		TracerProvider: tracerProvider,
		LoggerProvider: loggerProvider,
	}
	return providers, shutdown, nil
}
