package filesink

import (
	"errors"
	"io/fs"
	"testing"
)

func TestOpen_RejectTypedNilBackend(t *testing.T) {
	var backend *lifecycleBackend

	sink, err := Open(
		Config{Filename: "test.log"},
		func(Config) (Backend, error) {
			return backend, nil
		},
	)

	if !errors.Is(err, fs.ErrInvalid) {
		t.Errorf("acquisition error = %v; want fs.ErrInvalid", err)
	}

	if sink != nil {
		t.Error("typed-nil backend returned backend")
	}
}

func TestOpen_FailedFactoryRetainsOwnership(t *testing.T) {
	backend := &lifecycleBackend{}
	fault := errors.New("acquisition failed")

	sink, err := Open(
		Config{Filename: "test.log"},
		func(Config) (Backend, error) {
			// Deliberately violate the factory contract.
			// Ownership must not transfer on failure.
			return backend, fault
		},
	)

	if !errors.Is(err, fault) {
		t.Errorf("acquisition error = %v; want %v", err, fault)
	}

	if sink != nil {
		t.Error("failed acquisition returned backend")
	}

	if backend.writeCalls != 0 || backend.closeCalls != 0 {
		t.Error("acquisition accessed an unowned backend")
	}

	if err := backend.Close(); err != nil {
		t.Fatal(err)
	}
}

// A named slice can implement Backend without being a pointer.
// Nil validation must also handle nil-capable non-pointer types.
type sliceBackend []byte

func (b sliceBackend) Write(p []byte) (int, error) {
	return len(p), nil
}

func (b sliceBackend) Close() error {
	return nil
}

func (sliceBackend) Flush() error    { return nil }
func (sliceBackend) Sync() error     { return nil }
func (sliceBackend) Rotate() error   { return nil }
func (sliceBackend) Maintain() error { return nil }

func (sliceBackend) DeliveryDiagnostics() FailureHistory {
	return FailureHistory{}
}

func (sliceBackend) MaintenanceDiagnostics() FailureHistory {
	return FailureHistory{}
}

var _ Backend = sliceBackend(nil)

func TestOpen_RejectNilSliceBackend(t *testing.T) {
	var backend sliceBackend

	sink, err := Open(Config{}, func(Config) (Backend, error) {
		return backend, nil
	})

	if !errors.Is(err, fs.ErrInvalid) {
		t.Errorf("acquisition error = %v; want fs.ErrInvalid", err)
	}

	if sink != nil {
		t.Error("nil slice backend returned backend")
	}
}

func TestOpen_AcceptNonNilSliceBackend(t *testing.T) {
	backend := make(sliceBackend, 0)

	sink, err := Open(Config{}, func(Config) (Backend, error) {
		return backend, nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if sink == nil {
		t.Fatal("valid backend returned nil sink")
	}

	if err := sink.Close(); err != nil {
		t.Fatal(err)
	}
}

type valueBackend struct {
	inertBackend
}

func (valueBackend) Write(p []byte) (int, error) {
	return len(p), nil
}

func (valueBackend) Close() error {
	return nil
}

func TestOpen_AcceptValueBackend(t *testing.T) {
	sink, err := Open(Config{}, func(Config) (Backend, error) {
		return valueBackend{}, nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if sink == nil {
		t.Fatal("valid value backend returned nil sink")
	}

	if err := sink.Close(); err != nil {
		t.Fatal(err)
	}
}
