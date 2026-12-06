package middleware

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
)

const csrfCookieName = "csrf_token"

func generateCSRFToken() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(b), nil
}

func CSRFTokenHandler(w http.ResponseWriter, r *http.Request) {
	token, err := generateCSRFToken()
	if err != nil {
		http.Error(w, "failed to generate token", 500)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     csrfCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: false,
		SameSite: http.SameSiteLaxMode,
		Secure:   false,
	})

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"csrfToken":"` + token + `"}`))
}

func CSRFMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost &&
			r.Method != http.MethodPut &&
			r.Method != http.MethodDelete {
			next.ServeHTTP(w, r)
			return
		}

		// read a cookie
		c, err := r.Cookie(csrfCookieName)
		if err != nil || c.Value == "" {
			http.Error(w, `{"error":"CSRF cookie missing"}`, 403)
			return
		}

		// read a header
		header := r.Header.Get("X-CSRF-Token")
		if header == "" {
			http.Error(w, `{"error":"CSRF header missing"}`, 403)
			return
		}

		// compare
		if c.Value != header {
			http.Error(w, `{"error":"CSRF mismatch"}`, 403)
			return
		}

		next.ServeHTTP(w, r)
	})
}
