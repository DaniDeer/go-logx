package logx

import (
	"errors"
	"io"
	"io/fs"
	"testing"

	"github.com/DaniDeer/go-logx/internal/filesink"
)

type controlFileBackend struct {
	fakeFileBackend

	flushCalls    int
	syncCalls     int
	rotateCalls   int
	maintainCalls int

	flushErr    error
	syncErr     error
	rotateErr   error
	maintainErr error
}

var _ filesink.Backend = (*controlFileBackend)(nil)

func (b *controlFileBackend) Flush() error {
	b.flushCalls++

	if b.closed {
		return fs.ErrClosed
	}

	return b.flushErr
}

func (b *controlFileBackend) Sync() error {
	b.syncCalls++

	if b.closed {
		return fs.ErrClosed
	}

	return b.syncErr
}

func (b *controlFileBackend) Rotate() error {
	b.rotateCalls++

	if b.closed {
		return fs.ErrClosed
	}

	return b.rotateErr
}

func (b *controlFileBackend) Maintain() error {
	b.maintainCalls++

	if b.closed {
		return fs.ErrClosed
	}

	return b.maintainErr
}

func TestFileControl_ZeroValue(t *testing.T) {
	var control FileControl

	for _, operation := range []struct {
		name string
		call func() error
	}{
		{"Flush", control.Flush},
		{"Sync", control.Sync},
		{"Rotate", control.Rotate},
		{"Maintain", control.Maintain},
	} {
		t.Run(operation.name, func(t *testing.T) {
			if err := operation.call(); !errors.Is(err, fs.ErrClosed) {
				t.Errorf("error = %v; want fs.ErrClosed", err)
			}
		})
	}
}

func TestFileControl_Delegation(t *testing.T) {
	backend := &controlFileBackend{}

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

	if result.File == nil {
		t.Fatal("configured file sink returned no file control")
	}

	for _, operation := range []struct {
		name string
		call func() error
	}{
		{"Flush", result.File.Flush},
		{"Sync", result.File.Sync},
		{"Rotate", result.File.Rotate},
		{"Maintain", result.File.Maintain},
	} {
		t.Run(operation.name, func(t *testing.T) {
			if err := operation.call(); err != nil {
				t.Fatal(err)
			}
		})
	}

	if backend.flushCalls != 1 ||
		backend.syncCalls != 1 ||
		backend.rotateCalls != 1 ||
		backend.maintainCalls != 1 {
		t.Fatal("incorrect file control delegation")
	}

	if err := result.Cleanup(); err != nil {
		t.Fatal(err)
	}

	// Cleanup must delegate Close only.
	if backend.flushCalls != 1 ||
		backend.syncCalls != 1 ||
		backend.rotateCalls != 1 ||
		backend.maintainCalls != 1 {
		t.Fatal("cleanup implicitly invoked file control operations")
	}

	_, _, closes := backend.snapshot()

	if closes != 1 {
		t.Errorf("backend closes = %d; want 1", closes)
	}

	for _, operation := range []struct {
		name string
		call func() error
	}{
		{"Flush", result.File.Flush},
		{"Sync", result.File.Sync},
		{"Rotate", result.File.Rotate},
		{"Maintain", result.File.Maintain},
	} {
		t.Run(operation.name+" after cleanup", func(t *testing.T) {
			if err := operation.call(); !errors.Is(err, fs.ErrClosed) {
				t.Errorf("error = %v; want fs.ErrClosed", err)
			}
		})
	}
}

func TestFileControl_ErrorPreservation(t *testing.T) {
	backend := &controlFileBackend{
		flushErr:    errors.New("flush failure"),
		syncErr:     errors.New("sync failure"),
		rotateErr:   errors.New("rotation failure"),
		maintainErr: errors.New("maintenance failure"),
	}

	control := &FileControl{
		backend: backend,
	}

	for _, operation := range []struct {
		name string
		call func() error
		want error
	}{
		{"Flush", control.Flush, backend.flushErr},
		{"Sync", control.Sync, backend.syncErr},
		{"Rotate", control.Rotate, backend.rotateErr},
		{"Maintain", control.Maintain, backend.maintainErr},
	} {
		t.Run(operation.name, func(t *testing.T) {
			if err := operation.call(); err != operation.want { //nolint:errorlint // Exact error identity is required.
				t.Errorf("error = %v; want original error %v",
					err, operation.want)
			}
		})
	}
}
