package logx

import (
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/DaniDeer/go-logx/internal/filesink"
)

func TestLoggerConcurrency_DerivedDeliveryAndDiagnostics(t *testing.T) {
	const (
		workers = 16
		readers = 8
		records = 128
	)

	fault := errors.New("concurrent file delivery failed")

	backend := &fakeFileBackend{
		writeErr: fault,
	}

	logger, cleanup, diagnostics, err :=
		newLoggerWithDiagnostics(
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

	var group sync.WaitGroup

	start := make(chan struct{})

	for worker := range workers {
		group.Go(func() {
			derived := logger.With("worker", worker).
				WithGroup("operation")

			<-start

			for id := range records {
				derived.Info("delivery test", "id", id)
			}
		})
	}

	for range readers {
		group.Go(func() {
			<-start

			var previous uint64

			for range records {
				got := diagnostics.Snapshot()

				if !got.Console.Enabled ||
					!got.File.Enabled {
					t.Error("configuration changed")
				}

				if got.Console.Count != 0 ||
					got.Console.First != nil ||
					got.Console.Last != nil {
					t.Errorf("unexpected console failures: %+v",
						got.Console)
				}

				if got.File.Count < previous {
					t.Errorf("file counter regressed: %d -> %d",
						previous, got.File.Count)
				}

				if got.File.Count == 0 {
					if got.File.First != nil ||
						got.File.Last != nil {
						t.Error("inconsistent empty file snapshot")
					}
				} else if !errors.Is(got.File.First, fault) ||
					!errors.Is(got.File.Last, fault) {
					t.Errorf("inconsistent file snapshot: %+v",
						got.File)
				}

				previous = got.File.Count
			}
		})
	}

	close(start)
	group.Wait()

	const want = workers * records

	got := diagnostics.Snapshot()

	if got.File.Count != want ||
		!errors.Is(got.File.First, fault) ||
		!errors.Is(got.File.Last, fault) {
		t.Errorf("file diagnostics = %+v; want count %d",
			got.File, want)
	}

	if got.Console.Count != 0 {
		t.Error("file failure affected console diagnostics")
	}

	if err := cleanup(); !errors.Is(err, fault) {
		t.Errorf("cleanup lost runtime failure: %v", err)
	}

	_, writes, closes := backend.snapshot()

	if writes != want || closes != 1 {
		t.Errorf("writes=%d, closes=%d; want %d, 1",
			writes, closes, want)
	}
}

// blockingLifecycleBackend exposes an active write boundary.
// Atomic counters allow the test to inspect lifecycle progress
// independently of the managed sink mutex.
type blockingLifecycleBackend struct {
	entered chan struct{}
	release chan struct{}

	writes atomic.Int32
	closes atomic.Int32

	closeErr error
}

var _ filesink.Backend = (*blockingLifecycleBackend)(nil)

func (b *blockingLifecycleBackend) Write(p []byte) (int, error) {
	b.writes.Add(1)

	close(b.entered)
	<-b.release

	return len(p), nil
}

func (b *blockingLifecycleBackend) Close() error {
	b.closes.Add(1)

	return b.closeErr
}

func TestLoggerConcurrency_CleanupWaitsForActiveWrite(t *testing.T) {
	const callers = 16

	closeFault := errors.New("backend cleanup failed")

	backend := &blockingLifecycleBackend{
		entered:  make(chan struct{}),
		release:  make(chan struct{}),
		closeErr: closeFault,
	}

	logger, cleanup, diagnostics, err :=
		newLoggerWithDiagnostics(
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

	derived := logger.With("component", "active writer")

	writeResult := make(chan error, 1)
	cleanupResults := make(chan error, callers)

	go func() {
		record := slog.NewRecord(
			time.Now(),
			slog.LevelInfo,
			"active delivery",
			0,
		)

		writeResult <- derived.Handler().Handle(
			t.Context(),
			record,
		)
	}()

	<-backend.entered

	cleanupStarted := make(chan struct{}, callers)

	for range callers {
		go func() {
			cleanupStarted <- struct{}{}
			cleanupResults <- cleanup()
		}()
	}

	// Every caller has reached the cleanup invocation boundary.
	for range callers {
		<-cleanupStarted
	}

	// Mutex acquisition is not durably blocking for synctest.
	// Use a bounded real-time observation window while the
	// backend write remains blocked by the explicit barrier.
	timer := time.NewTimer(20 * time.Millisecond)
	<-timer.C

	if got := backend.closes.Load(); got != 0 {
		t.Errorf("backend closed during active write: %d", got)
	}

	if got := len(cleanupResults); got != 0 {
		t.Errorf("%d cleanup calls returned before write finished",
			got)
	}

	if len(writeResult) != 0 {
		t.Error("blocked write returned prematurely")
	}

	before := diagnostics.Snapshot()

	if before.Console.Count != 0 || before.File.Count != 0 {
		t.Errorf("unexpected active-write diagnostics: %+v", before)
	}

	close(backend.release)

	if err := <-writeResult; err != nil {
		t.Errorf("active write failed: %v", err)
	}

	var completed error

	for i := range callers {
		err := <-cleanupResults

		if !errors.Is(err, closeFault) {
			t.Errorf("cleanup caller %d lost close cause: %v",
				i, err)
		}

		if i == 0 {
			completed = err
		} else if !errors.Is(err, completed) {
			t.Errorf("cleanup caller %d received different result",
				i)
		}
	}

	if got := backend.closes.Load(); got != 1 {
		t.Errorf("backend closes = %d; want 1", got)
	}

	if got := backend.writes.Load(); got != 1 {
		t.Errorf("backend writes = %d; want 1", got)
	}

	record := slog.NewRecord(
		time.Now(),
		slog.LevelInfo,
		"post-cleanup delivery",
		0,
	)

	err = derived.Handler().Handle(t.Context(), record)

	if !errors.Is(err, fs.ErrClosed) {
		t.Errorf("post-cleanup handle = %v; want fs.ErrClosed",
			err)
	}

	after := diagnostics.Snapshot()

	if after.Console.Count != 0 ||
		after.File.Count != 1 ||
		!errors.Is(after.File.First, fs.ErrClosed) ||
		!errors.Is(after.File.Last, fs.ErrClosed) {
		t.Errorf("unexpected post-cleanup diagnostics: %+v",
			after)
	}

	err = cleanup()

	if !errors.Is(err, completed) ||
		errors.Is(err, fs.ErrClosed) {
		t.Errorf("post-cleanup observation changed result: %v",
			err)
	}

	if backend.writes.Load() != 1 ||
		backend.closes.Load() != 1 {
		t.Error("closed backend was accessed again")
	}
}

func TestLoggerConcurrency_DeliveryCleanupAndSnapshots(t *testing.T) {
	const (
		workers = 16
		readers = 8
		records = 128
		closers = 8
	)

	runtimeFault := errors.New("runtime delivery failed")
	closeFault := errors.New("resource cleanup failed")

	backend := &fakeFileBackend{
		writeErr: runtimeFault,
		closeErr: closeFault,
	}

	logger, cleanup, diagnostics, err :=
		newLoggerWithDiagnostics(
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

	// Establish a known runtime failure before cleanup can begin.
	logger.Info("initial delivery failure")

	var group sync.WaitGroup

	var runtimeFailures atomic.Int32
	var closedFailures atomic.Int32

	start := make(chan struct{})
	cleanupResults := make(chan error, closers)

	for worker := range workers {
		group.Go(func() {
			derived := logger.With("worker", worker)

			<-start

			for range records {
				record := slog.NewRecord(
					time.Now(),
					slog.LevelInfo,
					"concurrent delivery",
					0,
				)

				err := derived.Handler().Handle(
					t.Context(),
					record,
				)

				switch {
				case errors.Is(err, runtimeFault):
					runtimeFailures.Add(1)

				case errors.Is(err, fs.ErrClosed):
					closedFailures.Add(1)

				default:
					t.Errorf("unexpected handler result: %v", err)
				}
			}
		})
	}

	for range readers {
		group.Go(func() {
			<-start

			var previous uint64 = 1

			for range records {
				got := diagnostics.Snapshot()

				if got.Console.Count != 0 {
					t.Error("file failure affected console state")
				}

				if got.File.Count < previous {
					t.Errorf("counter regressed: %d -> %d",
						previous, got.File.Count)
				}

				if !errors.Is(got.File.First, runtimeFault) {
					t.Error("first runtime failure was lost")
				}

				if !errors.Is(got.File.Last, runtimeFault) &&
					!errors.Is(got.File.Last, fs.ErrClosed) {
					t.Errorf("unexpected last failure: %v",
						got.File.Last)
				}

				previous = got.File.Count
			}
		})
	}

	for range closers {
		group.Go(func() {
			<-start

			cleanupResults <- cleanup()
		})
	}

	close(start)
	group.Wait()

	var completed error

	for i := range closers {
		err := <-cleanupResults

		if !errors.Is(err, runtimeFault) ||
			!errors.Is(err, closeFault) {
			t.Errorf("cleanup caller %d lost failure causes: %v",
				i, err)
		}

		if i == 0 {
			completed = err
		} else if !errors.Is(err, completed) {
			t.Errorf("cleanup caller %d received different result",
				i)
		}
	}

	const attempts = workers * records

	runtimeCount := runtimeFailures.Load()
	closedCount := closedFailures.Load()

	if runtimeCount+closedCount != attempts {
		t.Errorf("runtime=%d, closed=%d; want total %d",
			runtimeCount, closedCount, attempts)
	}

	got := diagnostics.Snapshot()

	if got.File.Count != 1+attempts {
		t.Errorf("file observations = %d; want %d",
			got.File.Count, 1+attempts)
	}

	if got.Console.Count != 0 {
		t.Error("unexpected console delivery failures")
	}

	_, writes, closes := backend.snapshot()

	if writes != 1+int(runtimeCount) || closes != 1 {
		t.Errorf("writes=%d, closes=%d; want %d, 1",
			writes, closes, 1+int(runtimeCount))
	}

	logger.Info("late post-cleanup delivery")

	if got := diagnostics.Snapshot().File.Count; got != 2+attempts {
		t.Errorf("post-cleanup observations = %d; want %d",
			got, 2+attempts)
	}

	if err := cleanup(); !errors.Is(err, completed) {
		t.Errorf("completed cleanup changed: %v", err)
	}
}
