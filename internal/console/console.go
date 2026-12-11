// Package console constructs structured log handlers for borrowed
// output streams.
package console

import (
	"io"
	"log/slog"
)

// Config describes console formatting and filtering.
type Config struct {
	JSON      bool
	Level     slog.Level
	AddSource bool
}

// New creates a console handler using a borrowed writer.
//
// The caller retains ownership of the writer. The handler neither
// acquires nor closes the underlying output stream.
func New(writer io.Writer, config Config) slog.Handler {
	options := &slog.HandlerOptions{
		Level:     config.Level,
		AddSource: config.AddSource,
	}

	if config.JSON {
		return slog.NewJSONHandler(writer, options)
	}

	return slog.NewTextHandler(writer, options)
}
