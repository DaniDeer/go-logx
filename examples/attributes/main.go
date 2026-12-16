// Package main demonstrates attribute composition and error context extraction.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/DaniDeer/go-logx/attr"
	"github.com/DaniDeer/go-logx/errx"
	"github.com/DaniDeer/go-logx/logx"
)

func main() {
	os.Exit(execute())
}

func execute() (status int) {
	result, err := logx.New(logx.Config{
		Console: &logx.ConsoleConfig{JSON: true},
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

	ctx := context.Background()

	// Named groups organize related attributes into separate namespaces.
	logger = logger.With(
		attr.Group("request",
			slog.String("id", "req-42"),
			slog.String("operation", "create_order"),
		),
	)

	logger.InfoContext(ctx, "operation started",
		attr.Group("storage", attr.Args(
			"backend", "database",
			"operation", "insert",
		)...),
	)

	// Error enrichment preserves the underlying error and its context.
	err = errx.Wrap(
		errx.New("connection timeout",
			"component", "storage",
			"retryable", true,
		),
		"create order failed",
		"component", "orders",
		"order_id", "order-42",
	)

	// Standard logging retains the complete diagnostic representation.
	logger.ErrorContext(ctx, "operation failed", slog.Any("error", err))

	// Alternatively, extract the shared linear error context for a
	// custom diagnostic payload. Earlier attributes take precedence.
	payload := attr.Merge(
		attr.Args(
			"component", "reporting",
			"error_message", err.Error(),
		),
		errx.Attrs(err),
	)

	logger.LogAttrs(ctx, slog.LevelWarn, "diagnostic payload", payload...)

	return 0
}
