package httpserver

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/felix/weir/internal/api/auth"
	"github.com/felix/weir/internal/api/logsafe"
	"github.com/google/uuid"
)

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// RequestLog logs method, path, status, duration, and user id when present.
func RequestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		reqID := logsafe.String(r.Header.Get("X-Request-ID"))
		if reqID == "" {
			reqID = uuid.NewString()
		}
		path := logsafe.String(r.URL.Path)
		sw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(sw, r)
		attrs := []any{
			"request_id", reqID,
			"method", r.Method,
			"path", path,
			"status", sw.status,
			"duration_ms", time.Since(start).Milliseconds(),
		}
		if p, ok := auth.FromContext(r.Context()); ok {
			attrs = append(attrs, "user_id", p.UserID.String())
		}
		slog.Info("request", attrs...)
	})
}
