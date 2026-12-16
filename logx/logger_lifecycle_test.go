package logx

import (
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"testing"
	"time"

	"github.com/DaniDeer/go-logx/internal/filesink"
)

func TestLoggerLifecycle_IdempotentCleanup(t *testing.T) {
	backend := &fakeFileBackend{}

	result, err := newLogger(
		Config{
			File: &FileConfig{
				Filename: "test.log",
			},
		},
		io.Discard,
		func(filesink.Config) (filesink.Backend, error) {
			return backend, nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	result.Logger.Info("before cleanup")

	for range 5 {
		if err := result.Cleanup(); err != nil {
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

	result, err := newLogger(
		Config{
			File: &FileConfig{
				Filename: "test.log",
			},
		},
		io.Discard,
		func(filesink.Config) (filesink.Backend, error) {
			return backend, nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	first := result.Cleanup()

	if !errors.Is(first, fault) {
		t.Fatalf("first cleanup = %v; want %v", first, fault)
	}

	for range 4 {
		err := result.Cleanup()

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

			result, err := newLogger(
				Config{
					File: &FileConfig{
						Filename: "test.log",
					},
				},
				io.Discard,
				func(filesink.Config) (filesink.Backend, error) {
					return backend, nil
				},
			)
			if err != nil {
				t.Fatal(err)
			}

			derived := result.Logger.With("component", "derived")

			result.Logger.Info("before cleanup")

			if err := result.Cleanup(); !errors.Is(err, fault) {
				t.Fatalf("cleanup = %v; want %v", err, fault)
			}

			for _, instance := range []*slog.Logger{
				result.Logger,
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
			// but must not reopen the file sink or accept new records.
			result.Logger.Info("rejected logger write")
			derived.Info("rejected derived logger write")

			_, writes, closes := backend.snapshot()

			if writes != 1 {
				t.Errorf("backend writes = %d; want 1", writes)
			}

			if closes != 1 {
				t.Errorf("backend closes = %d; want 1", closes)
			}

			snapshot := result.Diagnostics.Snapshot()

			if !snapshot.File.Enabled ||
				snapshot.File.Delivery.Count != 4 ||
				!errors.Is(snapshot.File.Delivery.First, fs.ErrClosed) ||
				!errors.Is(snapshot.File.Delivery.Last, fs.ErrClosed) {
				t.Errorf("unexpected post-cleanup diagnostics: %+v",
					snapshot)
			}

			if err := result.Cleanup(); !errors.Is(err, fault) ||
				errors.Is(err, fs.ErrClosed) {
				t.Errorf("post-cleanup observations changed cleanup result: %v",
					err)
			}
		})
	}
}
