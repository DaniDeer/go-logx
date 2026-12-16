package filesink

import (
	"errors"
	"io/fs"
	"testing"
	"time"
)

func TestOpen_SuccessfulAcquisition(t *testing.T) {
	backend := &lifecycleBackend{}

	config := Config{
		Filename:   "test.log",
		MaxBytes:   1024 * 1024,
		MaxBackups: 3,
		MaxAge:     24 * time.Hour,
		Compress:   true,
	}

	acquisitions := 0

	sink, err := Open(config, func(received Config) (Backend, error) {
		acquisitions++

		if received != config {
			t.Errorf("configuration = %+v; want %+v",
				received, config)
		}

		return backend, nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if sink == nil {
		t.Fatal("successful acquisition returned nil sink")
	}

	if acquisitions != 1 {
		t.Errorf("acquisitions = %d; want 1", acquisitions)
	}

	if sink != backend {
		t.Fatal("acquisition did not return the original backend")
	}

	payload := []byte("managed record")

	n, err := sink.Write(payload)
	if n != len(payload) || err != nil {
		t.Fatalf("write = (%d, %v); want (%d, nil)",
			n, err, len(payload))
	}

	if err := sink.Close(); err != nil {
		t.Fatal(err)
	}

	if got := backend.data.String(); got != string(payload) {
		t.Errorf("backend output = %q; want %q", got, payload)
	}

	if backend.writeCalls != 1 || backend.closeCalls != 1 {
		t.Errorf("backend writes=%d, closes=%d; want 1, 1",
			backend.writeCalls, backend.closeCalls)
	}
}

func TestOpen_AcquisitionFailure(t *testing.T) {
	fault := errors.New("backend acquisition failed")
	acquisitions := 0

	sink, err := Open(
		Config{Filename: "test.log"},
		func(Config) (Backend, error) {
			acquisitions++
			return nil, fault
		},
	)

	if !errors.Is(err, fault) {
		t.Errorf("acquisition error = %v; want %v", err, fault)
	}

	if sink != nil {
		t.Error("failed acquisition returned backend")
	}

	if acquisitions != 1 {
		t.Errorf("acquisitions = %d; want 1", acquisitions)
	}
}

func TestOpen_RejectNilFactory(t *testing.T) {
	sink, err := Open(
		Config{Filename: "test.log"},
		nil,
	)

	if !errors.Is(err, fs.ErrInvalid) {
		t.Errorf("acquisition error = %v; want fs.ErrInvalid", err)
	}

	if sink != nil {
		t.Error("nil factory returned backend")
	}
}

func TestOpen_RejectNilBackend(t *testing.T) {
	acquisitions := 0

	sink, err := Open(
		Config{Filename: "test.log"},
		func(Config) (Backend, error) {
			acquisitions++
			return nil, nil
		},
	)

	if !errors.Is(err, fs.ErrInvalid) {
		t.Errorf("acquisition error = %v; want fs.ErrInvalid", err)
	}

	if sink != nil {
		t.Error("nil backend returned backend")
	}

	if acquisitions != 1 {
		t.Errorf("acquisitions = %d; want 1", acquisitions)
	}
}
