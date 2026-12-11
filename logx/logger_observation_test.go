package logx

import (
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/DaniDeer/go-logx/internal/filesink"
)

type observationConsoleWriter struct {
	fault      error
	writeCalls int
	closeCalls int
}

func (w *observationConsoleWriter) Write(p []byte) (int, error) {
	w.writeCalls++

	if w.fault != nil {
		return 0, w.fault
	}

	return len(p), nil
}

func (w *observationConsoleWriter) Close() error {
	w.closeCalls++
	return nil
}

func TestLoggerObservation_FileRuntimeFailure(t *testing.T) {
	fault := errors.New("file runtime delivery failed")

	backend := &fakeFileBackend{
		writeErr: fault,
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

	logger.Info("failed record")
	logger.With("component", "derived").Warn("derived failure")

	if err := cleanup(); !errors.Is(err, fault) {
		t.Errorf("missing file runtime failure: %v", err)
	}

	_, writes, closes := backend.snapshot()

	if writes != 2 || closes != 1 {
		t.Errorf("writes=%d, closes=%d; want 2, 1",
			writes, closes)
	}
}

func TestLoggerObservation_ConsoleRuntimeFailure(t *testing.T) {
	fault := errors.New("console runtime delivery failed")

	writer := &observationConsoleWriter{
		fault: fault,
	}

	logger, cleanup, err := newLoggerWithDependencies(
		Config{
			Console:     true,
			ConsoleJSON: true,
		},
		writer,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	logger.Info("failed console record")

	if err := cleanup(); !errors.Is(err, fault) {
		t.Errorf("missing console runtime failure: %v", err)
	}

	if writer.writeCalls != 1 || writer.closeCalls != 0 {
		t.Errorf("console writes=%d, closes=%d; want 1, 0",
			writer.writeCalls, writer.closeCalls)
	}
}

func TestLoggerObservation_AggregatedFailurePhases(t *testing.T) {
	consoleFault := errors.New("console delivery fault")
	fileFault := errors.New("file delivery fault")
	closeFault := errors.New("file cleanup fault")

	writer := &observationConsoleWriter{
		fault: consoleFault,
	}

	backend := &fakeFileBackend{
		writeErr: fileFault,
		closeErr: closeFault,
	}

	logger, cleanup, err := newLoggerWithDependencies(
		Config{
			Console: true,
			File:    "test.log",
		},
		writer,
		func(filesink.Config) (filesink.Backend, error) {
			return backend, nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	record := slog.NewRecord(
		time.Now(),
		slog.LevelInfo,
		"failed delivery",
		0,
	)

	err = logger.Handler().Handle(t.Context(), record)

	for _, fault := range []error{consoleFault, fileFault} {
		if !errors.Is(err, fault) {
			t.Errorf("handler lost delivery cause %v: %v",
				fault, err)
		}
	}

	completed := cleanup()

	for _, fault := range []error{
		consoleFault,
		fileFault,
		closeFault,
	} {
		if !errors.Is(completed, fault) {
			t.Errorf("cleanup lost failure cause %v: %v",
				fault, completed)
		}
	}

	if completed == nil {
		t.Fatal("expected aggregated cleanup failure")
	}

	message := completed.Error()

	for _, phase := range []string{
		"console runtime",
		"file runtime",
		"resource cleanup",
	} {
		if !strings.Contains(message, phase) {
			t.Errorf("cleanup missing failure phase %q: %v",
				phase, completed)
		}
	}
}

func TestLoggerObservation_BoundedRuntimeHistory(t *testing.T) {
	first := errors.New("original delivery failure")
	middle := errors.New("intermediate delivery failure")
	last := errors.New("latest delivery failure")

	backend := &fakeFileBackend{
		writeErr: first,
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

	logger.Info("first failure")

	backend.mu.Lock()
	backend.writeErr = middle
	backend.mu.Unlock()

	for range 1000 {
		logger.Info("intermediate failure")
	}

	backend.mu.Lock()
	backend.writeErr = last
	backend.mu.Unlock()

	logger.Info("last failure")

	err = cleanup()

	if !errors.Is(err, first) || !errors.Is(err, last) {
		t.Errorf("missing bounded runtime evidence: %v", err)
	}

	if errors.Is(err, middle) {
		t.Error("cleanup retained intermediate error history")
	}

	_, writes, closes := backend.snapshot()

	if writes != 1002 || closes != 1 {
		t.Errorf("writes=%d, closes=%d; want 1002, 1",
			writes, closes)
	}
}

func TestLoggerObservation_PersistentCleanupSnapshot(t *testing.T) {
	initialFault := errors.New("initial console fault")
	lateFault := errors.New("post-cleanup console fault")

	writer := &observationConsoleWriter{
		fault: initialFault,
	}

	backend := &fakeFileBackend{}

	logger, cleanup, err := newLoggerWithDependencies(
		Config{
			Console: true,
			File:    "test.log",
		},
		writer,
		func(filesink.Config) (filesink.Backend, error) {
			return backend, nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	logger.Info("before cleanup")

	completed := cleanup()

	if !errors.Is(completed, initialFault) {
		t.Errorf("missing initial runtime failure: %v", completed)
	}

	writer.fault = lateFault

	record := slog.NewRecord(
		time.Now(),
		slog.LevelInfo,
		"after cleanup",
		0,
	)

	err = logger.Handler().Handle(t.Context(), record)

	if !errors.Is(err, lateFault) ||
		!errors.Is(err, fs.ErrClosed) {
		t.Errorf("unexpected post-cleanup handler result: %v", err)
	}

	for range 5 {
		err := cleanup()

		if !errors.Is(err, initialFault) {
			t.Errorf("cleanup lost initial failure: %v", err)
		}

		if errors.Is(err, lateFault) ||
			errors.Is(err, fs.ErrClosed) {
			t.Errorf("post-cleanup failures changed result: %v", err)
		}

		if completed != nil && !errors.Is(err, completed) {
			t.Errorf("cleanup did not preserve completed result: %v",
				err)
		}
	}

	_, writes, closes := backend.snapshot()

	if writes != 1 || closes != 1 {
		t.Errorf("writes=%d, closes=%d; want 1, 1",
			writes, closes)
	}

	if writer.closeCalls != 0 {
		t.Error("cleanup closed borrowed console writer")
	}
}

func TestLoggerObservation_SuccessfulCleanupRemainsSuccessful(t *testing.T) {
	backend := &fakeFileBackend{}

	logger, cleanup, err := newLoggerWithDependencies(
		Config{
			Console: true,
			File:    "test.log",
		},
		io.Discard,
		func(filesink.Config) (filesink.Backend, error) {
			return backend, nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	logger.Info("successful delivery")

	if err := cleanup(); err != nil {
		t.Fatal(err)
	}

	logger.Info("post-cleanup delivery")

	for range 3 {
		if err := cleanup(); err != nil {
			t.Errorf("completed successful cleanup changed: %v", err)
		}
	}
}

func TestLoggerObservation_SingleFailureReportedOnce(t *testing.T) {
	fault := errors.New("unique-single-delivery-fault")

	backend := &fakeFileBackend{
		writeErr: fault,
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

	logger.Info("single failed delivery")

	err = cleanup()

	if !errors.Is(err, fault) {
		t.Fatalf("missing single runtime failure: %v", err)
	}

	if got := strings.Count(err.Error(), fault.Error()); got != 1 {
		t.Errorf("single runtime failure reported %d times; want 1",
			got)
	}
}
