package logx

import (
	"errors"
	"io"
	"io/fs"
	"testing"

	"github.com/DaniDeer/go-logx/internal/filesink"
)

// finalDeliveryBackend publishes a buffered delivery failure
// during Close, rather than before resource release.
type finalDeliveryBackend struct {
	fakeFileBackend

	delivery filesink.FailureHistory
}

var _ filesink.Backend = (*finalDeliveryBackend)(nil)

func (b *finalDeliveryBackend) Close() error {
	err := b.fakeFileBackend.Close()

	if err != nil {
		b.delivery = filesink.FailureHistory{
			Count: 1,
			First: err,
			Last:  err,
		}
	}

	return err
}

func (b *finalDeliveryBackend) DeliveryDiagnostics() filesink.FailureHistory {
	return b.delivery
}

func TestCleanup_FinalDeliveryFailure(t *testing.T) {
	fault := &fs.PathError{
		Op:   "write",
		Path: "application.log",
		Err:  io.ErrShortWrite,
	}

	backend := &finalDeliveryBackend{
		fakeFileBackend: fakeFileBackend{
			closeErr: fault,
		},
	}

	result, err := newLogger(
		Config{
			File: &FileConfig{
				Filename: "application.log",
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

	result.Logger.Info("pending record")

	before := result.Diagnostics.Snapshot()

	if before.File.BufferedDelivery != (FailureHistory{}) {
		t.Fatal("unexpected delivery failure before cleanup")
	}

	completed := result.Cleanup()

	if !errors.Is(completed, io.ErrShortWrite) {
		t.Fatalf("cleanup lost original cause: %v", completed)
	}

	var pathError *fs.PathError

	if !errors.As(completed, &pathError) || pathError != fault {
		t.Fatalf("cleanup lost original path error: %v", completed)
	}

	after := result.Diagnostics.Snapshot()

	history := after.File.BufferedDelivery

	if history.Count != 1 ||
		!errors.Is(history.First, fault) ||
		!errors.Is(history.Last, fault) {
		t.Fatalf("unexpected buffered delivery history: %+v", history)
	}

	if after.Console.Delivery != (FailureHistory{}) ||
		after.File.Delivery != (FailureHistory{}) ||
		after.File.Maintenance != (FailureHistory{}) {
		t.Fatalf("failure crossed diagnostic domains: %+v", after)
	}

	// The same underlying cause is observed at two distinct
	// boundaries. Both observations must remain represented.
	joined, ok := completed.(interface{ Unwrap() []error })
	if !ok {
		t.Fatal("expected aggregated cleanup errors")
	}

	causes := joined.Unwrap()

	if len(causes) != 2 {
		t.Fatalf("cleanup causes = %d; want 2", len(causes))
	}

	for _, cause := range causes {
		if !errors.Is(cause, fault) {
			t.Errorf("cleanup observation lost cause: %v", cause)
		}
	}

	if err := result.Cleanup(); !errors.Is(err, completed) {
		t.Fatalf("completed cleanup changed: %v", err)
	}

	_, writes, closes := backend.snapshot()

	if writes != 1 || closes != 1 {
		t.Errorf("writes = %d, closes = %d; want 1, 1",
			writes, closes)
	}
}
