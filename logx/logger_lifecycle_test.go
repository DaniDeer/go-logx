package logx

import (
	"errors"
	"io/fs"
	"log/slog"
	"testing"
	"time"

	"github.com/DaniDeer/go-logx/internal/filesink"
)

func TestLoggerLifecycle_IdempotentCleanup(t *testing.T) {
	backend := &fakeFileBackend{}

	logger, cleanup, err := newLogger(
		Config{File: "test.log"},
		func(filesink.Config) (filesink.Backend, error) {
			return backend, nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	logger.Info("before cleanup")

	for range 5 {
		if err := cleanup(); err != nil {
			t.Fatal(err)
		}
	}

	_, writes, closes := backend.snapshot()

	if writes != 1 {
		t.Errorf("backend writes = %d; want 1", writes)
	}

	if closes != 1 {
		t.Errorf("backend closes = %d; want 1", closes)
	}
}

func TestLoggerLifecycle_PersistentCleanupFailure(t *testing.T) {
	fault := errors.New("backend cleanup failure")

	backend := &fakeFileBackend{
		closeErr: fault,
	}

	_, cleanup, err := newLogger(
		Config{File: "test.log"},
		func(filesink.Config) (filesink.Backend, error) {
			return backend, nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	first := cleanup()

	if !errors.Is(first, fault) {
		t.Fatalf("first cleanup = %v; want %v", first, fault)
	}

	for range 4 {
		err := cleanup()

		if !errors.Is(err, fault) || !errors.Is(err, first) {
			t.Errorf("cleanup = %v; want stored failure %v",
				err, first)
		}
	}

	_, _, closes := backend.snapshot()

	if closes != 1 {
		t.Errorf("backend closes = %d; want 1", closes)
	}
}

func TestLoggerLifecycle_RejectWriteAfterCleanup(t *testing.T) {
	for _, fault := range []error{
		nil,
		errors.New("backend cleanup failure"),
	} {
		name := "successful cleanup"
		if fault != nil {
			name = "failed cleanup"
		}

		t.Run(name, func(t *testing.T) {
			backend := &fakeFileBackend{
				closeErr: fault,
			}

			logger, cleanup, err := newLogger(
				Config{File: "test.log"},
				func(filesink.Config) (filesink.Backend, error) {
					return backend, nil
				},
			)
			if err != nil {
				t.Fatal(err)
			}

			derived := logger.With("component", "derived")

			logger.Info("before cleanup")

			if err := cleanup(); !errors.Is(err, fault) {
				t.Fatalf("cleanup = %v; want %v", err, fault)
			}

			for _, instance := range []*slog.Logger{
				logger,
				derived,
			} {
				record := slog.NewRecord(
					time.Now(),
					slog.LevelInfo,
					"after cleanup",
					0,
				)

				err := instance.Handler().Handle(
					t.Context(),
					record,
				)

				if !errors.Is(err, fs.ErrClosed) {
					t.Errorf("handler error = %v; want fs.ErrClosed",
						err)
				}
			}

			// Logger methods do not return handler errors,
			// but must not reopen or access the backend.
			logger.Info("rejected logger write")
			derived.Info("rejected derived logger write")

			_, writes, closes := backend.snapshot()

			if writes != 1 {
				t.Errorf("backend writes = %d; want 1", writes)
			}

			if closes != 1 {
				t.Errorf("backend closes = %d; want 1", closes)
			}
		})
	}
}
