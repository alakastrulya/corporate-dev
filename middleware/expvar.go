package middleware

import (
	"expvar"
	"net/http"
	"time"
)

var (
	totalRequests   = expvar.NewInt("requests_total")
	errorRequests   = expvar.NewInt("requests_errors_total")
	responseTimeAvg = expvar.NewFloat("response_time_ms_avg")

	// private vars
	totalResponseTime float64
)

func ExpvarMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		start := time.Now()
		totalRequests.Add(1)

		// Capture status code
		rw := &statusRecorder{ResponseWriter: w, status: 200}
		next.ServeHTTP(rw, r)

		duration := time.Since(start).Milliseconds()

		totalResponseTime += float64(duration)
		avg := totalResponseTime / float64(totalRequests.Value())
		responseTimeAvg.Set(avg)

		// Если HTTP код >= 400 — считаем ошибкой
		if rw.status >= 400 {
			errorRequests.Add(1)
		}
	})
}

// recorder для чтения HTTP статуса
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (rec *statusRecorder) WriteHeader(code int) {
	rec.status = code
	rec.ResponseWriter.WriteHeader(code)
}
