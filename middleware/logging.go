package middleware

import (
	"net/http"
	"strconv"
	"time"

	"midterm/utils"
)

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Логируем входящий запрос
		userID := "anonymous"
		if uid := r.Context().Value("user_id"); uid != nil {
			if id, ok := uid.(uint); ok {
				userID = "user_" + strconv.FormatUint(uint64(id), 10)
			}
		}

		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(wrapped, r)

		latency := time.Since(start)
		latencyMs := float64(latency.Microseconds()) / 1000.0

		// Основной лог запроса
		utils.Logger().Info("http_request",
			"method", r.Method,
			"path", r.URL.Path,
			"query", r.URL.RawQuery,
			"status", wrapped.statusCode,
			"latency_ms", latencyMs,
			"ip", r.RemoteAddr,
			"user_agent", r.UserAgent(),
			"user_id", userID,
		)

		// Медленный запрос — отдельно
		if latency > 2*time.Second {
			utils.Logger().Warn("slow_request",
				"method", r.Method,
				"path", r.URL.Path,
				"latency_ms", latencyMs,
				"user_id", userID,
			)
		}
	})
}
