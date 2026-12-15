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

	result.Logger.Info("failed record")
	result.Logger.With("component", "derived").Warn("derived failure")

	if err := result.Cleanup(); !errors.Is(err, fault) {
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

	result, err := newLogger(
		Config{
			Console: &ConsoleConfig{
				JSON: true,
			},
		},
		writer,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	result.Logger.Info("failed console record")

	if err := result.Cleanup(); !errors.Is(err, fault) {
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
	bufferedFault := errors.New("buffered delivery fault")
	maintenanceFault := errors.New("archive maintenance fault")

	writer := &observationConsoleWriter{
		fault: consoleFault,
	}

	backend := &diagnosticFileBackend{
		fakeFileBackend: fakeFileBackend{
			writeErr: fileFault,
			closeErr: closeFault,
		},
		delivery: filesink.FailureHistory{
			Count: 1,
			First: bufferedFault,
			Last:  bufferedFault,
		},
		maintenance: filesink.FailureHistory{
			Count: 1,
			First: maintenanceFault,
			Last:  maintenanceFault,
		},
	}

	result, err := newLogger(
		Config{
			Console: &ConsoleConfig{},
			File: &FileConfig{
				Filename: "test.log",
			},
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

	err = result.Logger.Handler().Handle(t.Context(), record)

	for _, fault := range []error{consoleFault, fileFault} {
		if !errors.Is(err, fault) {
			t.Errorf("handler lost delivery cause %v: %v",
				fault, err)
		}
	}

	completed := result.Cleanup()

	if completed == nil {
		t.Fatal("expected aggregated cleanup failure")
	}

	faults := []struct {
		domain string
		cause  error
	}{
		{"resource cleanup", closeFault},
		{"console delivery", consoleFault},
		{"file delivery", fileFault},
		{"file buffered delivery", bufferedFault},
		{"file maintenance", maintenanceFault},
	}

	message := completed.Error()

	for _, fault := range faults {
		if !errors.Is(completed, fault.cause) {
			t.Errorf("cleanup lost %s cause: %v",
				fault.domain, completed)
		}

		if !strings.Contains(message, fault.domain+":") {
			t.Errorf("cleanup missing failure domain %q: %v",
				fault.domain, completed)
		}

		if got := strings.Count(message, fault.cause.Error()); got != 1 {
			t.Errorf("%s cause reported %d times; want 1",
				fault.domain, got)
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

	result.Logger.Info("first failure")

	backend.mu.Lock()
	backend.writeErr = middle
	backend.mu.Unlock()

	for range 1000 {
		result.Logger.Info("intermediate failure")
	}

	backend.mu.Lock()
	backend.writeErr = last
	backend.mu.Unlock()

	result.Logger.Info("last failure")

	history := result.Diagnostics.Snapshot().File.Delivery

	if history.Count != 1002 ||
		!errors.Is(history.First, first) ||
		!errors.Is(history.Last, last) {
		t.Errorf("unexpected bounded failure history: %+v", history)
	}

	err = result.Cleanup()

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

	result, err := newLogger(
		Config{
			Console: &ConsoleConfig{},
			File: &FileConfig{
				Filename: "test.log",
			},
		},
		writer,
		func(filesink.Config) (filesink.Backend, error) {
			return backend, nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	result.Logger.Info("before cleanup")

	completed := result.Cleanup()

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

	err = result.Logger.Handler().Handle(t.Context(), record)

	if !errors.Is(err, lateFault) ||
		!errors.Is(err, fs.ErrClosed) {
		t.Errorf("unexpected post-cleanup handler result: %v", err)
	}

	snapshot := result.Diagnostics.Snapshot()

	if snapshot.Console.Delivery.Count != 2 ||
		!errors.Is(snapshot.Console.Delivery.First, initialFault) ||
		!errors.Is(snapshot.Console.Delivery.Last, lateFault) {
		t.Errorf("unexpected live console diagnostics: %+v",
			snapshot.Console)
	}

	if snapshot.File.Delivery.Count != 1 ||
		!errors.Is(snapshot.File.Delivery.First, fs.ErrClosed) ||
		!errors.Is(snapshot.File.Delivery.Last, fs.ErrClosed) {
		t.Errorf("unexpected live file diagnostics: %+v",
			snapshot.File)
	}

	for range 5 {
		err := result.Cleanup()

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

	result, err := newLogger(
		Config{
			Console: &ConsoleConfig{},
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

	result.Logger.Info("successful delivery")

	if err := result.Cleanup(); err != nil {
		t.Fatal(err)
	}

	result.Logger.Info("post-cleanup delivery")

	for range 3 {
		if err := result.Cleanup(); err != nil {
			t.Errorf("completed successful cleanup changed: %v", err)
		}
	}
}

func TestLoggerObservation_SingleFailureReportedOnce(t *testing.T) {
	fault := errors.New("unique-single-delivery-fault")

	backend := &fakeFileBackend{
		writeErr: fault,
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

	result.Logger.Info("single failed delivery")

	err = result.Cleanup()

	if !errors.Is(err, fault) {
		t.Fatalf("missing single runtime failure: %v", err)
	}

	if got := strings.Count(err.Error(), fault.Error()); got != 1 {
		t.Errorf("single runtime failure reported %d times; want 1",
			got)
	}
}
