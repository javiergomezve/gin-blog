package middleware

import (
	"net/http"
	"time"

	"blog/internal/sys/app"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		v, _ := r.Context().Value(app.KeyValues).(*app.Values)
		traceID := ""
		if v != nil {
			traceID = v.TraceID
		}

		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		app.Log.Printf("[%s] %s %s %s %d %v",
			traceID, r.RemoteAddr, r.Method, r.URL.Path, rec.status, time.Since(start),
		)
	})
}
