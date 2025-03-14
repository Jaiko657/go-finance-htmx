package main

import (
	"context"
	"log/slog"
	"os"

	"go-finance-htmx/internal/config"
	"go-finance-htmx/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config load failed", "error", err)
		os.Exit(1)
	}

	built, err := server.NewBuilder().
		WithConfig(cfg).
		WithLogger(slog.Default()).
		Build(context.Background())
	if err != nil {
		slog.Error("server build failed", "error", err)
		os.Exit(1)
	}

	if err := built.RunUntilSignal(); err != nil {
		slog.Error("shutdown error", "error", err)
		os.Exit(1)
	}
}
