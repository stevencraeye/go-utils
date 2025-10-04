package observability

import (
	"os"
	"strconv"
)

// LoadConfig reads configuration from environment variables and returns a Config struct.
// It sets up resource, metrics, traces, and logs configuration for observability providers.
func LoadConfig() Config {
	return Config{
		Resource: Resource{
			ServiceName: os.Getenv("SERVICE_NAME"),
		},
		Metrics: Metrics{
			Enable:                getEnvBool("OTEL_METRICS_ENABLE", false),
			Endpoint:              os.Getenv("OTEL_EXPORTER_OTLP_METRICS_ENDPOINT"),
			ExportIntervalSeconds: getEnvInt("OTEL_METRIC_EXPORT_INTERVAL", 60),
		},
		Traces: Traces{
			Enable:   getEnvBool("OTEL_TRACES_ENABLE", false),
			Endpoint: os.Getenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT"),
		},
		Logs: Logs{
			Enable:              getEnvBool("OTEL_LOGS_ENABLE", false),
			Endpoint:            os.Getenv("OTEL_EXPORTER_OTLP_LOGS_ENDPOINT"),
			ExporterCompression: os.Getenv("OTEL_EXPORTER_OTLP_LOGS_COMPRESSION"),
		},
	}
}

type Config struct {
	Resource Resource
	Metrics  Metrics
	Traces   Traces
	Logs     Logs
}

type Resource struct {
	ServiceName string
}

type Metrics struct {
	Enable                bool
	Endpoint              string // Metrics exporter endpoint eg. 'http://otel-collector:4318'
	ExportIntervalSeconds int    // Metrics export interval eg. '60s'
}

type Traces struct {
	Enable   bool
	Endpoint string // Traces exporter endpoint eg. 'http://otel-collector:4318'
}

type Logs struct {
	Enable              bool
	Endpoint            string // Logs exporter endpoint eg. 'http://otel-collector:4318'
	ExporterCompression string // Compression type for logs exporter eg. 'gzip'
}

// getEnvBool reads a boolean from environment or returns default.
func getEnvBool(key string, def bool) bool {
	if v := os.Getenv(key); v != "" {
		b, err := strconv.ParseBool(v)
		if err == nil {
			return b
		}
	}
	return def
}

// getEnvDuration reads a duration from environment or returns default.
// func getEnvDuration(key string, def time.Duration) time.Duration {
// 	if v := os.Getenv(key); v != "" {
// 		d, err := time.ParseDuration(v)
// 		if err == nil {
// 			return d
// 		}
// 	}
// 	return def
// }

// getEnvInt reads an int from environment or returns default.
func getEnvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		i, err := strconv.Atoi(v)
		if err == nil {
			return i
		}
	}
	return def
}
