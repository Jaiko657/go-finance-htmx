package http

import (
	"log/slog"
	"net/http"
	"strings"

	"go-finance-htmx/internal/domain"
	"go-finance-htmx/internal/observability"
)

func RespondError(w http.ResponseWriter, r *http.Request, err error, log *slog.Logger) {
	if err == nil {
		return
	}
	status, message := domain.HTTPStatus(err)
	if log == nil {
		log = slog.Default()
	}
	l := observability.LoggerFromRequest(r.Context(), log)
	if status >= http.StatusInternalServerError {
		l.Error("request error", "error", err, "status", status)
	}
	if isAPIRequest(r) {
		WriteErr(w, status, message)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(message))
}

func isAPIRequest(r *http.Request) bool {
	return strings.HasPrefix(r.URL.Path, "/api/") ||
		strings.Contains(r.Header.Get("Accept"), "application/json")
}

type HandlerE func(w http.ResponseWriter, r *http.Request) error

func HandleE(log *slog.Logger, h HandlerE) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			RespondError(w, r, err, log)
		}
	}
}
