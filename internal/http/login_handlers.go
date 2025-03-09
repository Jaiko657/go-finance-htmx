package http

import (
	"net/http"

	"go-finance-htmx/internal/auth"
	"go-finance-htmx/internal/repos"
)

func loginFormHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := CSRFTokenFromContext(r.Context())
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		form := `<!DOCTYPE html><html><body><form method="POST" action="/login">` +
			`<input type="hidden" name="csrf_token" value="` + token + `">` +
			`<input name="email" type="email" required placeholder="Email">` +
			`<input name="password" type="password" required placeholder="Password">` +
			`<button type="submit">Login</button></form></body></html>`
		w.Write([]byte(form))
	}
}

func loginSubmitHandler(store *auth.Store, userRepo repos.UserRepo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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
		u, err := userRepo.GetByEmail(r.Context(), email)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}
		if !auth.CheckPassword(u.PasswordHash, password) {
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}
		store.Set(w, u.ID)
		http.Redirect(w, r, "/", http.StatusFound)
	}
}

func logoutHandler(store *auth.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		store.Clear(w)
		http.Redirect(w, r, "/login", http.StatusFound)
	}
}

func dashboardPlaceholderHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := CSRFTokenFromContext(r.Context())
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		body := `<!DOCTYPE html><html><body><p>Dashboard</p>` +
			`<form method="POST" action="/logout">` +
			`<input type="hidden" name="csrf_token" value="` + token + `">` +
			`<button type="submit">Logout</button></form></body></html>`
		w.Write([]byte(body))
	}
}
