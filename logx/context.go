package logx

import (
	"context"
	"log/slog"
)

type contextKey struct{}

// WithLogger returns a derived context containing the supplied logger.
// A nil logger shadows any previously stored logger and causes FromContext
// to use the standard default logger.
//
// The parent context must not be nil. Logger resource ownership remains
// with the caller.
func WithLogger(
	ctx context.Context,
	logger *slog.Logger,
) context.Context {
	return context.WithValue(
		ctx,
		contextKey{},
		logger,
	)
}

// FromContext returns the logger stored in ctx.
// If no non-nil logger is present, it returns the current slog.Default().
//
// The context must not be nil. This function does not modify the global
// default logger or acquire ownership of logger resources.
func FromContext(
	ctx context.Context,
) *slog.Logger {
	logger, ok := ctx.Value(
		contextKey{},
	).(*slog.Logger)

	if !ok || logger == nil {
		return slog.Default()
	}

	return logger
}
