// middleware/recovery.go
package middleware

import (
	"net/http"
	"runtime/debug"

	"midterm/utils"
)

func RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				stack := string(debug.Stack())

				utils.Logger().Error("panic_recovered",
					"error", err,
					"stack", stack,
					"path", r.URL.Path,
					"method", r.Method,
					"ip", r.RemoteAddr,
				)

				http.Error(w, `{"error":"Internal server error"}`, http.StatusInternalServerError)
			}
		}()

		next.ServeHTTP(w, r)
	})
}
