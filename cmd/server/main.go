package main

import (
	"context"
	"log/slog"
	stdhttp "net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"go-finance-htmx/internal/app"
	"go-finance-htmx/internal/auth"
	"go-finance-htmx/internal/config"
	"go-finance-htmx/internal/db"
	"go-finance-htmx/internal/http"
	"go-finance-htmx/internal/observability"
	"go-finance-htmx/internal/repos/postgres"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config load failed", "error", err)
		os.Exit(1)
	}
	log := slog.Default()
	ctx := context.Background()
	tp, err := observability.InitTracerProvider(ctx, cfg.OtelServiceName, cfg.OtelExporterOTLPEndpoint)
	if err != nil {
		log.Error("tracer init failed", "error", err)
		os.Exit(1)
	}
	defer func() { _ = tp.Shutdown(ctx) }()
	_, metricsHandler, err := observability.InitMeterProvider(ctx, cfg.OtelServiceName)
	if err != nil {
		log.Error("meter init failed", "error", err)
		os.Exit(1)
	}
	database, err := db.Open(cfg.DatabaseURL)
	if err != nil {
		log.Error("db open failed", "error", err)
		os.Exit(1)
	}
	defer database.Close()
	userRepo := postgres.NewUserRepo(database)
	txRepo := postgres.NewTransactionRepo(database)
	catRepo := postgres.NewCategoryRepo(database)
	txSvc := app.NewTransactionService(txRepo, catRepo)
	catSvc := app.NewCategoryService(catRepo)
	sessionStore := auth.NewStore(cfg.SessionSecret)
	csrfSecret := []byte(cfg.SessionSecret)
	if len(csrfSecret) < 32 {
		csrfSecret = make([]byte, 32)
		copy(csrfSecret, cfg.SessionSecret)
	}
	router := http.Router(http.RouterDeps{
		Cfg:            cfg,
		Log:            log,
		MetricsHandler: metricsHandler,
		SessionStore:   sessionStore,
		CSRFSecret:     csrfSecret,
		UserRepo:       userRepo,
		TxSvc:          txSvc,
		CatSvc:         catSvc,
	})
	server := &stdhttp.Server{
		Addr:    ":" + strconv.Itoa(cfg.Port),
		Handler: router,
	}
	go func() {
		if err := server.ListenAndServe(); err != nil && err != stdhttp.ErrServerClosed {
			log.Error("server error", "error", err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
}
