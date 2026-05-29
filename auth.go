package main

import (
	"crypto/subtle"
	"net/http"
)

// apiKeyAuth wraps a handler and rejects requests that do not present
// the correct API key in the X-API-Key header.
//
// crypto/subtle.ConstantTimeCompare is used to avoid leaking information
// about the key through timing differences.
func apiKeyAuth(expectedKey string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		provided := r.Header.Get("X-API-Key")
		if subtle.ConstantTimeCompare([]byte(provided), []byte(expectedKey)) != 1 {
			writeError(w, http.StatusUnauthorized, "missing or invalid API key")
			return
		}
		next.ServeHTTP(w, r)
	})
}
