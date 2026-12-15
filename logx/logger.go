package logx

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"runtime"
	"sync"

	"github.com/DaniDeer/go-logx/internal/console"
	"github.com/DaniDeer/go-logx/internal/filesink"
	"github.com/DaniDeer/go-logx/internal/lifecycle"
	"github.com/DaniDeer/go-logx/internal/observation"
)

// Cleanup releases resources owned by the logger and reports
// resource release errors together with bounded historical
// failure evidence.
//
// Repeated and concurrent calls return the same completed result.
// Later logging operations do not change that result.
//
// Callers requiring a final report of all attempted deliveries must
// stop and join their logging producers before invoking Cleanup.
type Cleanup func() error

// New creates a logger with its cleanup, diagnostics, and optional
// file control handles.
//
// On initialization failure, New returns a nil result.
func New(config Config) (*Result, error) {
	return newLogger(
		config,
		os.Stderr,
		filesink.NewFileSink,
	)
}

func newLogger(
	config Config,
	consoleWriter io.Writer,
	openBackend filesink.Factory,
) (*Result, error) {
	var handlers []slog.Handler

	manager := &lifecycle.Manager{}
	diagnostics := &Diagnostics{}

	var fileControl *FileControl

	if config.Console != nil {
		settings := *config.Console

		handler := console.New(
			consoleWriter,
			console.Config{
				JSON:      settings.JSON,
				Level:     settings.Level,
				AddSource: settings.AddSource,
			},
		)

		diagnostics.console = &observation.State{}

		handlers = append(
			handlers,
			observation.NewHandler(
				handler,
				diagnostics.console,
			),
		)
	}

	if config.File != nil {
		settings := *config.File
		policy := resolveFilePolicy(settings.Policy)

		sink, err := filesink.Open(
			filesink.Config{
				Filename:            settings.Filename,
				MaxBytes:            policy.Rotation.MaxBytes,
				MaxBackups:          policy.Retention.MaxBackups,
				MaxAge:              policy.Retention.MaxAge,
				MaxTotalBytes:       policy.Retention.MaxTotalBytes,
				Compress:            policy.Compression,
				MaintenanceInterval: policy.Maintenance.Interval,
				BufferMaxBytes:      policy.Buffer.MaxBytes,
				BufferMaxDelay:      policy.Buffer.MaxDelay,
			},
			openBackend,
		)
		if err != nil {
			return nil, errors.Join(
				fmt.Errorf("initialize file sink: %w", err),
				manager.Close(),
			)
		}

		if err := manager.Register(sink.Close); err != nil {
			return nil, errors.Join(
				fmt.Errorf("register file sink cleanup: %w", err),
				sink.Close(),
				manager.Close(),
			)
		}

		handler := slog.NewJSONHandler(
			sink,
			&slog.HandlerOptions{
				Level:     settings.Level,
				AddSource: settings.AddSource,
			},
		)

		diagnostics.file = &observation.State{}
		diagnostics.backend = sink

		fileControl = &FileControl{
			backend: sink,
		}

		handlers = append(
			handlers,
			observation.NewHandler(
				handler,
				diagnostics.file,
			),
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
		build := *config.Build

		logger = logger.With(slog.Attr{
			Key: "build",
			Value: slog.GroupValue(
				slog.String("version", build.Version),
				slog.String("commit", build.Commit),
				slog.String("date", build.Date),
				slog.String("go", runtime.Version()),
			),
		})
	}

	cleanup := sync.OnceValue(func() error {
		resourceErr := manager.Close()

		return collectCleanupErrors(
			resourceErr,
			diagnostics.Snapshot(),
		)
	})

	return &Result{
		Logger:      logger,
		Cleanup:     cleanup,
		Diagnostics: diagnostics,
		File:        fileControl,
	}, nil
}
