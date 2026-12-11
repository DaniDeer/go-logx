package logx

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"runtime"
	"sync"
	"time"

	"github.com/DaniDeer/go-logx/internal/console"
	"github.com/DaniDeer/go-logx/internal/filesink"
	"github.com/DaniDeer/go-logx/internal/lifecycle"
	"github.com/DaniDeer/go-logx/internal/observation"
)

// Cleanup releases resources owned by the logger and reports
// resource release errors together with bounded evidence of runtime
// delivery failures observed before its diagnostic snapshots.
//
// Repeated and concurrent calls return the same completed result.
// Later logging operations do not change that result.
//
// Callers requiring a final report of all attempted deliveries must
// stop and join their logging producers before invoking Cleanup.
type Cleanup func() error

// New creates a logger and its resource cleanup function.
func New(config Config) (*slog.Logger, Cleanup, error) {
	logger, cleanup, _, err := NewWithDiagnostics(config)

	return logger, cleanup, err
}

// NewWithDiagnostics creates a logger, its cleanup function and a
// read-only diagnostic handle. On initialization failure, all three
// result values are nil.
func NewWithDiagnostics(config Config) (
	*slog.Logger, Cleanup, *Diagnostics, error,
) {
	return newLoggerWithDiagnostics(
		config,
		os.Stderr,
		filesink.NewLumberjack,
	)
}

func newLogger(
	config Config,
	openBackend filesink.Factory,
) (*slog.Logger, Cleanup, error) {
	return newLoggerWithDependencies(
		config,
		os.Stderr,
		openBackend,
	)
}

func newLoggerWithDependencies(
	config Config,
	consoleWriter io.Writer,
	openBackend filesink.Factory,
) (*slog.Logger, Cleanup, error) {
	logger, cleanup, _, err := newLoggerWithDiagnostics(
		config,
		consoleWriter,
		openBackend,
	)

	return logger, cleanup, err
}

func newLoggerWithDiagnostics(
	config Config,
	consoleWriter io.Writer,
	openBackend filesink.Factory,
) (*slog.Logger, Cleanup, *Diagnostics, error) {
	var handlers []slog.Handler

	manager := &lifecycle.Manager{}

	var consoleState *observation.State
	var fileState *observation.State

	if config.Console {
		handler := console.New(
			consoleWriter,
			console.Config{
				JSON:      config.ConsoleJSON,
				Level:     config.Level,
				AddSource: config.AddSource,
			},
		)

		consoleState = &observation.State{}

		handlers = append(
			handlers,
			observation.NewHandler(handler, consoleState),
		)
	}

	if config.File != "" {
		sink, err := filesink.Open(
			filesink.Config{
				Filename:   config.File,
				MaxBytes:   100 * 1024 * 1024,
				MaxBackups: 5,
				MaxAge:     30 * 24 * time.Hour,
				Compress:   true,
			},
			openBackend,
		)
		if err != nil {
			return nil, nil, nil, errors.Join(
				fmt.Errorf("initialize file sink: %w", err),
				manager.Close(),
			)
		}

		if err := manager.Register(sink.Close); err != nil {
			return nil, nil, nil, errors.Join(
				fmt.Errorf("register file sink cleanup: %w", err),
				sink.Close(),
				manager.Close(),
			)
		}

		fileHandler := slog.NewJSONHandler(
			sink,
			&slog.HandlerOptions{
				Level:     config.FileLevel,
				AddSource: config.AddSource,
			},
		)

		fileState = &observation.State{}

		handlers = append(
			handlers,
			observation.NewHandler(fileHandler, fileState),
		)
	}

	logger := slog.New(NewMultiHandler(handlers...))

	if len(config.DefaultAttrs) > 0 {
		args := make([]any, len(config.DefaultAttrs))
		for i, attr := range config.DefaultAttrs {
			args[i] = attr
		}

		logger = logger.With(args...)
	}

	if config.Build != nil {
		logger = logger.With(slog.Attr{
			Key: "build",
			Value: slog.GroupValue(
				slog.String("version", config.Build.Version),
				slog.String("commit", config.Build.Commit),
				slog.String("date", config.Build.Date),
				slog.String("go", runtime.Version()),
			),
		})
	}

	cleanup := sync.OnceValue(func() error {
		var errs []error

		if err := manager.Close(); err != nil {
			errs = append(errs, fmt.Errorf("resource cleanup: %w", err))
		}

		if consoleState != nil {
			if err := consoleState.Snapshot().Err(); err != nil {
				errs = append(errs, fmt.Errorf("console runtime: %w", err))
			}
		}

		if fileState != nil {
			if err := fileState.Snapshot().Err(); err != nil {
				errs = append(errs, fmt.Errorf("file runtime: %w", err))
			}
		}

		return errors.Join(errs...)
	})

	return logger, cleanup, &Diagnostics{
		console: consoleState,
		file:    fileState,
	}, nil
}
