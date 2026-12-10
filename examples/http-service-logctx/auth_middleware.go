package main

import (
	"errors"
	"net/http"
)

// authMiddleware demonstrates LogContext enrichment with a mock identity.
// This is example-only authentication and must not be used in production.
func authMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer demo-token" {
				httpError(r.Context(), w, http.StatusUnauthorized,
					errors.New("missing or invalid authorization"))
				return
			}

			if logCtx, ok := r.Context().Value(logContextKey).(*LogContext); ok {
				logCtx.Username = "demo-user"
			}

			next.ServeHTTP(w, r)
		})
	}
}
