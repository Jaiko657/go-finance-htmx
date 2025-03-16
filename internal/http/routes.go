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
	r.Use(Metrics(d.Cfg.OtelServiceName))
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
	loginH := &LoginHandlers{Store: d.SessionStore, UserRepo: d.UserRepo}
	r.Get("/login", loginH.LoginForm)
	r.Post("/login", loginH.LoginSubmit)
	r.Post("/logout", loginH.Logout)
	r.Get("/swagger", swaggerUIHandler())
	r.HandleFunc("/api/openapi.yaml", openAPIHandler())
	r.Group(func(r chi.Router) {
		r.Use(RequireAuth(d.SessionStore))
		dashH := &DashboardHandlers{TxSvc: d.TxSvc, Log: d.Log}
		r.Get("/", dashH.Dashboard)
		catH := &CategoryHandlers{CatSvc: d.CatSvc, Log: d.Log}
		r.Get("/categories", catH.List)
		r.Get("/categories/new", catH.New)
		r.Post("/categories", catH.Create)
		r.Get("/categories/{id}/edit", catH.Edit)
		r.Put("/categories/{id}", catH.Update)
		r.Delete("/categories/{id}", catH.Delete)
		txH := &TransactionHandlers{TxSvc: d.TxSvc, CatSvc: d.CatSvc, Log: d.Log}
		r.Get("/transactions", txH.List)
		r.Get("/transactions/partial/list", txH.PartialList)
		r.Get("/transactions/new", txH.New)
		r.Post("/transactions", txH.Create)
		r.Get("/transactions/{id}/edit", txH.Edit)
		r.Put("/transactions/{id}", txH.Update)
		r.Delete("/transactions/{id}", txH.Delete)
	})
	r.Group(func(r chi.Router) {
		r.Use(RequireAuth(d.SessionStore))
		catH := &CategoryHandlers{CatSvc: d.CatSvc, Log: d.Log}
		txH := &TransactionHandlers{TxSvc: d.TxSvc, CatSvc: d.CatSvc, Log: d.Log}
		r.Route("/api/v1", func(r chi.Router) {
			r.Get("/categories", catH.ListAPI)
			r.Post("/categories", catH.CreateAPI)
			r.Get("/categories/{id}", catH.GetAPI)
			r.Put("/categories/{id}", catH.UpdateAPI)
			r.Delete("/categories/{id}", catH.DeleteAPI)
			r.Get("/transactions", txH.ListAPI)
			r.Post("/transactions", txH.CreateAPI)
			r.Get("/transactions/{id}", txH.GetAPI)
			r.Put("/transactions/{id}", txH.UpdateAPI)
			r.Delete("/transactions/{id}", txH.DeleteAPI)
			r.Get("/summary/monthly", txH.MonthlySummary)
		})
	})
	return r
}
