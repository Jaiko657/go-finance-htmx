package config

import (
	"errors"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var (
	ErrMissingDatabaseURL = errors.New("DATABASE_URL is required")
	ErrMissingSessionSecret = errors.New("SESSION_SECRET is required")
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

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, ErrMissingDatabaseURL
	}
	secret := os.Getenv("SESSION_SECRET")
	if secret == "" {
		return nil, ErrMissingSessionSecret
	}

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
		DatabaseURL:              dbURL,
		SessionSecret:            secret,
		OtelExporterOTLPEndpoint: os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"),
		OtelServiceName:          otelService,
	}, nil
}
