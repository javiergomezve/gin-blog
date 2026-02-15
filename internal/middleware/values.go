package middleware

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/http"

	"blog/internal/sys/app"
)

func Values(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, 8)
		rand.Read(b)

		v := app.Values{
			TraceID: fmt.Sprintf("%x", b),
		}

		ctx := context.WithValue(r.Context(), app.KeyValues, &v)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
