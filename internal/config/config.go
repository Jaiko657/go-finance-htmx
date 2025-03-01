package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                     int
	AppEnv                   string
	DatabaseURL              string
	SessionSecret            string
	OtelExporterOTLPEndpoint string
	OtelServiceName          string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	port := 8080
	if p := os.Getenv("PORT"); p != "" {
		if v, err := strconv.Atoi(p); err == nil {
			port = v
		}
	}

	appEnv := os.Getenv("APP_ENV")
	if appEnv == "" {
		appEnv = "development"
	}

	otelService := os.Getenv("OTEL_SERVICE_NAME")
	if otelService == "" {
		otelService = "go-finance-htmx"
	}

	return &Config{
		Port:                     port,
		AppEnv:                   appEnv,
		DatabaseURL:              os.Getenv("DATABASE_URL"),
		SessionSecret:            os.Getenv("SESSION_SECRET"),
		OtelExporterOTLPEndpoint: os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"),
		OtelServiceName:          otelService,
	}, nil
}
