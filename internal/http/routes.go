package http

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"go-finance-htmx/internal/app"
	"go-finance-htmx/internal/auth"
	"go-finance-htmx/internal/config"
	"go-finance-htmx/internal/repos"
)

type RouterDeps struct {
	Cfg            *config.Config
	Log            *slog.Logger
	MetricsHandler http.Handler
	SessionStore   *auth.Store
	CSRFSecret     []byte
	UserRepo       repos.UserRepo
	TxSvc          *app.TransactionService
	CatSvc         *app.CategoryService
}

func Router(d RouterDeps) http.Handler {
	r := chi.NewRouter()
	r.Use(RequestID)
	r.Use(Tracing(d.Cfg.OtelServiceName))
	r.Use(Logger(d.Log))
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)
	r.Use(middleware.Timeout(60 * time.Second))
	r.Use(CSRF(d.CSRFSecret))
	r.Handle("/static/*", http.StripPrefix("/static", http.FileServer(http.Dir("web/static"))))
	if d.MetricsHandler != nil {
		r.Handle("/metrics", d.MetricsHandler)
	}
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})
	r.Get("/login", loginFormHandler())
	r.Post("/login", loginSubmitHandler(d.SessionStore, d.UserRepo))
	r.Post("/logout", logoutHandler(d.SessionStore))
	r.Get("/swagger", swaggerUIHandler())
	r.HandleFunc("/api/openapi.yaml", openAPIHandler())
	r.Group(func(r chi.Router) {
		r.Use(RequireAuth(d.SessionStore))
		r.Get("/", dashboardPlaceholderHandler())
	})
	r.Group(func(r chi.Router) {
		r.Use(RequireAuth(d.SessionStore))
		api := &APIHandlers{TxSvc: d.TxSvc, CatSvc: d.CatSvc}
		r.Route("/api/v1", func(r chi.Router) {
			r.Get("/categories", api.ListCategories)
			r.Post("/categories", api.CreateCategory)
			r.Get("/categories/{id}", api.GetCategory)
			r.Put("/categories/{id}", api.UpdateCategory)
			r.Delete("/categories/{id}", api.DeleteCategory)
			r.Get("/transactions", api.ListTransactions)
			r.Post("/transactions", api.CreateTransaction)
			r.Get("/transactions/{id}", api.GetTransaction)
			r.Put("/transactions/{id}", api.UpdateTransaction)
			r.Delete("/transactions/{id}", api.DeleteTransaction)
			r.Get("/summary/monthly", api.MonthlySummary)
		})
	})
	return r
}
