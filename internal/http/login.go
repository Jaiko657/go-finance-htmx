package http

import (
	"net/http"

	"go-finance-htmx/internal/auth"
	"go-finance-htmx/internal/http/templates"
	"go-finance-htmx/internal/repos"
)

type LoginHandlers struct {
	Store    *auth.Store
	UserRepo repos.UserRepo
}

func (h *LoginHandlers) LoginForm(w http.ResponseWriter, r *http.Request) {
	token := CSRFTokenFromContext(r.Context())
	errorMsg := ""
	if r.URL.Query().Get("error") == "invalid" {
		errorMsg = "Invalid email or password."
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = templates.LoginPage(token, errorMsg).Render(r.Context(), w)
}

func (h *LoginHandlers) LoginSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	email := r.FormValue("email")
	password := r.FormValue("password")
	if email == "" || password == "" {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	u, err := h.UserRepo.GetByEmail(r.Context(), email)
	if err != nil {
		http.Redirect(w, r, "/login?error=invalid", http.StatusFound)
		return
	}
	if !auth.CheckPassword(u.PasswordHash, password) {
		http.Redirect(w, r, "/login?error=invalid", http.StatusFound)
		return
	}
	h.Store.Set(w, u.ID)
	http.Redirect(w, r, "/", http.StatusFound)
}

func (h *LoginHandlers) Logout(w http.ResponseWriter, r *http.Request) {
	h.Store.Clear(w)
	http.Redirect(w, r, "/login", http.StatusFound)
}
