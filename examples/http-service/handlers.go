package main

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/DaniDeer/go-logx/errx"
	"github.com/DaniDeer/go-logx/logx"
)

// FetchUsers demonstrates a service operation that inherits the
// request logger and returns failures to its caller.
func fetchUsers(ctx context.Context) ([]User, error) {
	logger := logx.FromContext(ctx).With(
		slog.String("component", "user_service"),
	)

	logger.DebugContext(ctx, "fetching users")

	if err := ctx.Err(); err != nil {
		return nil, errx.Wrap(err, "fetch users canceled")
	}

	return []User{
		{ID: "demo-user"},
	}, nil
}

func handleUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := logx.FromContext(ctx)

	// Explicit failure mode for demonstrating structured diagnostics.
	if r.URL.Query().Get("fail") == "true" {
		err := errx.Wrap(
			errx.New("storage unavailable",
				"component", "storage",
				"retryable", true,
			),
			"fetch users failed",
		)

		logger.ErrorContext(ctx, "request failed",
			slog.Any("error", err),
		)

		// Internal diagnostic details must not reach the client.
		http.Error(w, "internal server error",
			http.StatusInternalServerError,
		)
		return
	}

	users, err := fetchUsers(ctx)
	if err != nil {
		logger.ErrorContext(ctx, "request failed",
			slog.Any("error", err),
		)
		http.Error(w, "internal server error",
			http.StatusInternalServerError,
		)
		return
	}

	logger.DebugContext(ctx, "users fetched",
		slog.Int("user_count", len(users)),
	)

	if _, err := w.Write([]byte("ok\n")); err != nil {
		logger.ErrorContext(ctx, "write response failed",
			slog.Any("error", err),
		)
	}
}
