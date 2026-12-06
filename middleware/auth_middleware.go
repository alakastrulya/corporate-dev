package middleware

import (
	"context"
	"net/http"
	"strings"

	"midterm/utils"
)

func JwtAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		var tokenString string

		if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
			tokenString = strings.TrimPrefix(authHeader, "Bearer ")
		} else if c, err := r.Cookie("token"); err == nil {
			tokenString = c.Value
		}

		if tokenString == "" {
			utils.LogWarning("auth_missing_token", "ip", r.RemoteAddr, "path", r.URL.Path)
			http.Error(w, "missing authorization", http.StatusUnauthorized)
			return
		}

		claims, err := utils.ValidateToken(tokenString)
		if err != nil {
			utils.LogWarning("auth_invalid_token", "ip", r.RemoteAddr, "error", err)
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), "user_id", claims.UserID)
		ctx = context.WithValue(ctx, "role", claims.Role)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
