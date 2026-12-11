package observation

import (
	"errors"
	"log/slog"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// observationWriter returns a fixed error without mutable state.
// It is safe to share between independent handlers.
type observationWriter struct {
	fault error
}

func (w observationWriter) Write(p []byte) (int, error) {
	if w.fault != nil {
		return 0, w.fault
	}

	return len(p), nil
}

func TestObservedHandler_DerivedStateSharing(t *testing.T) {
	var state State

	fault := errors.New("shared delivery failure")

	root := slog.New(NewHandler(
		slog.NewJSONHandler(
			observationWriter{fault: fault},
			nil,
		),
		&state,
	))

	attributed := root.With("component", "network")
	grouped := root.WithGroup("connection")
	nested := attributed.WithGroup("runtime").
		With("id", "test-runtime")

	loggers := []*slog.Logger{
		root,
		attributed,
		grouped,
		nested,
	}

	for i, logger := range loggers {
		logger.Info("failed delivery")

		got := state.Snapshot()

		if got.Count != uint64(i+1) ||
			!errors.Is(got.First, fault) ||
			!errors.Is(got.Last, fault) {
			t.Errorf("logger %d: unexpected state %+v", i, got)
		}
	}
}

func TestObservedHandler_IndependentStates(t *testing.T) {
	var first State
	var second State

	firstFault := errors.New("first component failure")
	secondFault := errors.New("second component failure")

	firstLogger := slog.New(NewHandler(
		slog.NewJSONHandler(
			observationWriter{fault: firstFault},
			nil,
		),
		&first,
	))

	secondLogger := slog.New(NewHandler(
		slog.NewJSONHandler(
			observationWriter{fault: secondFault},
			nil,
		),
		&second,
	))

	firstLogger.Info("first failure")

	if got := second.Snapshot(); got.Count != 0 {
		t.Errorf("first handler affected second state: %+v", got)
	}

	secondLogger.Info("second failure")
	secondLogger.Info("third failure")

	gotFirst := first.Snapshot()
	gotSecond := second.Snapshot()

	if gotFirst.Count != 1 ||
		!errors.Is(gotFirst.First, firstFault) ||
		!errors.Is(gotFirst.Last, firstFault) {
		t.Errorf("unexpected first state: %+v", gotFirst)
	}

	if gotSecond.Count != 2 ||
		!errors.Is(gotSecond.First, secondFault) ||
		!errors.Is(gotSecond.Last, secondFault) {
		t.Errorf("unexpected second state: %+v", gotSecond)
	}
}

func TestObservedHandler_ConcurrentDerivedDelivery(t *testing.T) {
	const (
		workers = 16
		readers = 8
		records = 128
	)

	var state State
	var group sync.WaitGroup

	fault := errors.New("concurrent delivery failure")

	root := slog.New(NewHandler(
		slog.NewJSONHandler(
			observationWriter{fault: fault},
			nil,
		),
		&state,
	))

	successful := slog.New(NewHandler(
		slog.NewJSONHandler(observationWriter{}, nil),
		&state,
	))

	start := make(chan struct{})

	for worker := range workers {
		group.Go(func() {
			logger := root.With("worker", worker).
				WithGroup("operation")

			healthyLogger := successful.With("worker", worker)

			<-start

			for id := range records {
				logger.Info("failed delivery", "id", id)
				healthyLogger.Info("successful delivery", "id", id)
			}
		})
	}

	for range readers {
		group.Go(func() {
			<-start

			var previous uint64

			for range records {
				got := state.Snapshot()

				if got.Count < previous {
					t.Errorf("counter regressed: %d -> %d",
						previous, got.Count)
				}

				if got.Count == 0 {
					if got.First != nil || got.Last != nil {
						t.Error("inconsistent empty snapshot")
					}
				} else if !errors.Is(got.First, fault) ||
					!errors.Is(got.Last, fault) {
					t.Errorf("inconsistent populated snapshot: %+v",
						got)
				}

				previous = got.Count
			}
		})
	}

	close(start)
	group.Wait()

	got := state.Snapshot()

	const want = workers * records

	if got.Count != want ||
		!errors.Is(got.First, fault) ||
		!errors.Is(got.Last, fault) {
		t.Errorf("final state = %+v; want count %d", got, want)
	}
}

type blockingObservationWriter struct {
	entered chan struct{}
	release chan struct{}
	fault   error
}

func (w blockingObservationWriter) Write(_ []byte) (int, error) {
	close(w.entered)
	<-w.release

	return 0, w.fault
}

func TestObservedHandler_BlockedDeliveryIsolation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var state State

		blockedFault := errors.New("blocked delivery failed")
		independentFault := errors.New("independent delivery failed")

		entered := make(chan struct{})
		release := make(chan struct{})

		blocked := NewHandler(
			slog.NewJSONHandler(
				blockingObservationWriter{
					entered: entered,
					release: release,
					fault:   blockedFault,
				},
				nil,
			),
			&state,
		)

		independent := NewHandler(
			slog.NewJSONHandler(
				observationWriter{fault: independentFault},
				nil,
			),
			&state,
		)

		blockedResult := make(chan error, 1)
		independentResult := make(chan error, 1)

		go func() {
			record := slog.NewRecord(
				time.Now(),
				slog.LevelInfo,
				"blocked delivery",
				0,
			)

			blockedResult <- blocked.Handle(t.Context(), record)
		}()

		<-entered

		go func() {
			record := slog.NewRecord(
				time.Now(),
				slog.LevelInfo,
				"independent delivery",
				0,
			)

			independentResult <- independent.Handle(t.Context(), record)
		}()

		synctest.Wait()

		select {
		case err := <-independentResult:
			if !errors.Is(err, independentFault) {
				t.Errorf("independent error = %v; want %v",
					err, independentFault)
			}
		default:
			t.Error("independent delivery blocked behind another handler")
		}

		got := state.Snapshot()

		if got.Count != 1 ||
			!errors.Is(got.First, independentFault) ||
			!errors.Is(got.Last, independentFault) {
			t.Errorf("unexpected state before release: %+v", got)
		}

		close(release)

		if err := <-blockedResult; !errors.Is(err, blockedFault) {
			t.Errorf("blocked delivery error = %v; want %v",
				err, blockedFault)
		}

		got = state.Snapshot()

		if got.Count != 2 ||
			!errors.Is(got.First, independentFault) ||
			!errors.Is(got.Last, blockedFault) {
			t.Errorf("unexpected state after release: %+v", got)
		}
	})
}

func TestObservedHandler_SuccessDoesNotLockState(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var state State

		handler := NewHandler(
			slog.NewJSONHandler(observationWriter{}, nil),
			&state,
		)

		result := make(chan error, 1)

		// Hold the observation lock while the underlying
		// handler completes a successful delivery.
		state.mu.Lock()

		go func() {
			record := slog.NewRecord(
				time.Now(),
				slog.LevelInfo,
				"successful delivery",
				0,
			)

			result <- handler.Handle(t.Context(), record)
		}()

		synctest.Wait()

		select {
		case err := <-result:
			if err != nil {
				t.Errorf("successful delivery returned error: %v", err)
			}
		default:
			t.Error("successful delivery requires observation state lock")
		}

		state.mu.Unlock()

		synctest.Wait()

		if got := state.Snapshot().Count; got != 0 {
			t.Errorf("successful delivery recorded %d failures", got)
		}
	})
}
