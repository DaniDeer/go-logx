package main

import (
	"log/slog"
	"net/http"

	"github.com/DaniDeer/go-logx/logx"
)

// authMiddleware demonstrates logger enrichment with a mock identity.
// This is example-only authentication and must not be used in production.
func authMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			logger := logx.FromContext(ctx)

			if r.Header.Get("Authorization") != "Bearer demo-token" {
				logger.Warn("request rejected: missing or invalid authorization")
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			authedCtx := logx.WithLogger(
				ctx,
				logger.With(slog.String("user_id", "demo-user")),
			)

			next.ServeHTTP(w, r.WithContext(authedCtx))
		})
	}
}
