package http

import (
	"log/slog"
	"net/http"
	"time"

	"go-finance-htmx/internal/app"
	"go-finance-htmx/internal/http/templates"
)

type DashboardHandlers struct {
	TxSvc *app.TransactionService
	Log   *slog.Logger
}

func (h *DashboardHandlers) Dashboard(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	now := time.Now().UTC()
	year, month := now.Year(), int(now.Month())
	summary, err := h.TxSvc.MonthlySummary(r.Context(), userID, year, month)
	if err != nil {
		RespondError(w, r, err, h.Log)
		return
	}
	view := templates.IncomeExpenseSummary{
		Year:         summary.Year,
		Month:        summary.Month,
		IncomeCents:  summary.IncomeCents,
		ExpenseCents: summary.ExpenseCents,
	}
	token := CSRFTokenFromContext(r.Context())
	isHX := r.Header.Get("HX-Request") != ""
	if isHX {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = templates.Dashboard(view).Render(r.Context(), w)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = templates.BaseLayout("Dashboard", token, templates.Dashboard(view)).Render(r.Context(), w)
}
