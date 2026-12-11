package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/DaniDeer/go-logx/logx"
	"github.com/google/uuid"
)

type requestIDKey struct{}

func requestIDMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Generate a local ID instead of trusting arbitrary client input.
			id := uuid.NewString()
			w.Header().Set("X-Request-ID", id)

			ctx := context.WithValue(r.Context(), requestIDKey{}, id)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func requestIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

// statusWriter records the final response status for the completion event.
// It is intended for the ordinary, non-streaming handlers in this example.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *statusWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}

	w.ResponseWriter.WriteHeader(status)

	if status >= 200 || status == http.StatusSwitchingProtocols {
		w.status = status
	}
}

func (w *statusWriter) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}

	return w.ResponseWriter.Write(data)
}

func (w *statusWriter) StatusCode() int {
	if w.status == 0 {
		return http.StatusOK
	}

	return w.status
}

func reqLoggerMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestLogger := logger.With(
				slog.String("request_id", requestIDFrom(r.Context())),
				slog.String("method", r.Method),
			)

			ctx := logx.WithLogger(r.Context(), requestLogger)
			start := time.Now()

			response := &statusWriter{ResponseWriter: w}

			next.ServeHTTP(response, r.WithContext(ctx))

			requestLogger.InfoContext(ctx, "request completed",
				slog.Int("response_status", response.StatusCode()),
				slog.Duration("duration", time.Since(start)),
			)
		})
	}
}

// authMiddleware demonstrates scoped logger enrichment only.
// This is NOT a production authentication implementation.
func authMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			logger := logx.FromContext(ctx)

			if r.Header.Get("Authorization") != "Bearer demo-token" {
				logger.WarnContext(ctx, "request rejected")
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			// Log a separate demo identity, never the credential itself.
			ctx = logx.WithLogger(ctx, logger.With(
				slog.String("user_id", "demo-user"),
			))

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
