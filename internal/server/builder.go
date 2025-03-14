package server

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

type Builder struct {
	cfg *config.Config
	log *slog.Logger
}

type Built struct {
	Server   *stdhttp.Server
	Shutdown func(context.Context) error
}

func NewBuilder() *Builder {
	return &Builder{log: slog.Default()}
}

func (b *Builder) WithConfig(cfg *config.Config) *Builder {
	b.cfg = cfg
	return b
}

func (b *Builder) WithLogger(log *slog.Logger) *Builder {
	if log != nil {
		b.log = log
	}
	return b
}

func (b *Builder) Build(ctx context.Context) (*Built, error) {
	if b.cfg == nil {
		panic("server: WithConfig required before Build")
	}

	tp, err := observability.InitTracerProvider(ctx, b.cfg.OtelServiceName, b.cfg.OtelExporterOTLPEndpoint)
	if err != nil {
		return nil, err
	}

	_, metricsHandler, err := observability.InitMeterProvider(ctx, b.cfg.OtelServiceName)
	if err != nil {
		_ = tp.Shutdown(ctx)
		return nil, err
	}

	database, err := db.Open(b.cfg.DatabaseURL)
	if err != nil {
		_ = tp.Shutdown(ctx)
		return nil, err
	}

	userRepo := postgres.NewUserRepo(database)
	txRepo := postgres.NewTransactionRepo(database)
	catRepo := postgres.NewCategoryRepo(database)
	txSvc := app.NewTransactionService(txRepo, catRepo)
	catSvc := app.NewCategoryService(catRepo)
	sessionStore := auth.NewStore(b.cfg.SessionSecret)
	csrfSecret := []byte(b.cfg.SessionSecret)
	if len(csrfSecret) < 32 {
		csrfSecret = make([]byte, 32)
		copy(csrfSecret, b.cfg.SessionSecret)
	}

	router := http.Router(http.RouterDeps{
		Cfg:            b.cfg,
		Log:            b.log,
		MetricsHandler: metricsHandler,
		SessionStore:   sessionStore,
		CSRFSecret:     csrfSecret,
		UserRepo:       userRepo,
		TxSvc:          txSvc,
		CatSvc:         catSvc,
	})

	srv := &stdhttp.Server{
		Addr:    ":" + strconv.Itoa(b.cfg.Port),
		Handler: router,
	}

	shutdown := func(shutdownCtx context.Context) error {
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return err
		}
		_ = database.Close()
		_ = tp.Shutdown(shutdownCtx)
		return nil
	}

	return &Built{Server: srv, Shutdown: shutdown}, nil
}

func (b *Built) Run() error {
	return b.Server.ListenAndServe()
}

func (b *Built) RunUntilSignal() error {
	go func() {
		if err := b.Server.ListenAndServe(); err != nil && err != stdhttp.ErrServerClosed {
			slog.Default().Error("server error", "error", err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return b.Shutdown(shutdownCtx)
}
