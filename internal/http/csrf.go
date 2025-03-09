package http

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"strings"
)

const csrfCookieName = "csrf_token"
const csrfFormField = "csrf_token"
const csrfHeader = "X-CSRF-Token"

type csrfCtxKey struct{}

func CSRF(secret []byte) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, err := r.Cookie(csrfCookieName)
			if err != nil || token.Value == "" {
				token = &http.Cookie{
					Name:     csrfCookieName,
					Value:    newCSRFToken(),
					Path:     "/",
					MaxAge:   86400 * 2,
					HttpOnly: true,
					SameSite: http.SameSiteLaxMode,
				}
				http.SetCookie(w, token)
			}
			ctx := context.WithValue(r.Context(), csrfCtxKey{}, token.Value)
			r = r.WithContext(ctx)
			if !strings.HasPrefix(r.URL.Path, "/api") && (r.Method == "POST" || r.Method == "PUT" || r.Method == "DELETE" || r.Method == "PATCH") {
				got := r.FormValue(csrfFormField)
				if got == "" {
					got = r.Header.Get(csrfHeader)
				}
				if got != token.Value {
					http.Error(w, "forbidden", http.StatusForbidden)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func CSRFTokenFromContext(ctx context.Context) string {
	v, _ := ctx.Value(csrfCtxKey{}).(string)
	return v
}

func newCSRFToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}
