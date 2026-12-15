// Package main demonstrates scoped logger enrichment through context.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/DaniDeer/go-logx/errx"
	"github.com/DaniDeer/go-logx/logx"
)

func main() {
	os.Exit(execute())
}

func execute() (status int) {
	result, err := logx.New(logx.Config{
		Console: &logx.ConsoleConfig{JSON: true},
		DefaultAttrs: []slog.Attr{
			slog.String("service", "order-api"),
		},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "initialize logger: %v\n", err)
		return 1
	}

	logger := result.Logger

	defer func() {
		if err := result.Cleanup(); err != nil {
			fmt.Fprintf(os.Stderr, "clean up logger: %v\n", err)
			status = 1
		}
	}()

	ctx := logx.WithLogger(context.Background(), logger)

	logger.InfoContext(ctx, "service started")

	processRequest(ctx, "req-42")
	processRequest(ctx, "req-43")

	logger.InfoContext(ctx, "service stopped")

	return 0
}

func processRequest(ctx context.Context, requestID string) {
	// Derive a request logger without modifying the parent logger.
	logger := logx.FromContext(ctx).With(
		slog.String("request_id", requestID),
	)
	ctx = logx.WithLogger(ctx, logger)

	logger.InfoContext(ctx, "request started")

	if err := queryStorage(ctx); err != nil {
		logger.ErrorContext(ctx, "request failed", slog.Any("error", err))
	}
}

func queryStorage(ctx context.Context) error {
	// Component-specific attributes remain local to this derived logger.
	logger := logx.FromContext(ctx).With(
		slog.String("component", "storage"),
	)

	logger.InfoContext(ctx, "querying storage")

	// Return errors to the caller rather than logging the same failure twice.
	return errx.New("storage unavailable",
		"component", "storage",
		"retryable", true,
	)
}
