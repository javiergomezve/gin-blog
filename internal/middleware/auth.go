package middleware

import (
	"encoding/json"
	"net/http"
	"strings"

	"blog/internal/sys/app"
)

func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if header == "" {
			respondError(w, http.StatusUnauthorized, "missing authorization header")
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			respondError(w, http.StatusUnauthorized, "invalid authorization format")
			return
		}

		token := parts[1]

		// TODO: validar token real (JWT, session, etc.)
		// Por ahora se acepta cualquier token no vacío como user ID
		if token == "" {
			respondError(w, http.StatusUnauthorized, "empty token")
			return
		}

		v, _ := r.Context().Value(app.KeyValues).(*app.Values)
		if v != nil {
			v.UserID = token
		}

		next.ServeHTTP(w, r)
	})
}

func respondError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
