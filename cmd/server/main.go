package main

import (
	"log/slog"
	"os"

	"go-finance-htmx/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config load failed", "error", err)
		os.Exit(1)
	}

	slog.Info("config loaded",
		"port", cfg.Port,
		"app_env", cfg.AppEnv,
		"otel_service", cfg.OtelServiceName,
	)

	slog.Info("server placeholder", "port", cfg.Port)
}
