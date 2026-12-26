package main

import (
	"crypto/subtle"
	"net/http"
)

func deviceTokenMiddleware(expectedToken string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		providedToken := r.Header.Get("X-Device-Token")

		if providedToken == "" ||
			subtle.ConstantTimeCompare(
				[]byte(providedToken),
				[]byte(expectedToken),
			) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}
