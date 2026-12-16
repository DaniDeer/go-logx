package logx

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/DaniDeer/go-logx/internal/filesink"
)

// fakeFileBackend provides instance-local fault injection without
// depending on a filesystem or a concrete third-party backend.
type fakeFileBackend struct {
	inertFileOperations

	mu sync.Mutex

	data       bytes.Buffer
	writeCalls int
	closeCalls int

	closed   bool
	writeErr error
	closeErr error
}

var _ filesink.Backend = (*fakeFileBackend)(nil)

func (f *fakeFileBackend) Write(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.closed {
		return 0, fs.ErrClosed
	}

	f.writeCalls++

	if f.writeErr != nil {
		return 0, f.writeErr
	}

	return f.data.Write(p)
}

func (f *fakeFileBackend) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.closeCalls++
	f.closed = true

	return f.closeErr
}

func (f *fakeFileBackend) snapshot() (
	data string,
	writes int,
	closes int,
) {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.data.String(), f.writeCalls, f.closeCalls
}

func TestLoggerBackend_ConfigurationMapping(t *testing.T) {
	backend := &fakeFileBackend{}

	var acquired filesink.Config
	calls := 0

	result, err := newLogger(
		Config{
			File: &FileConfig{
				Filename: "service.log",
				Level:    slog.LevelInfo,
			},
		},
		io.Discard,
		func(config filesink.Config) (filesink.Backend, error) {
			calls++
			acquired = config
			return backend, nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	want := filesink.Config{
		Filename:            "service.log",
		MaxBytes:            100 * 1024 * 1024,
		MaxBackups:          5,
		MaxAge:              30 * 24 * time.Hour,
		MaxTotalBytes:       0,
		Compress:            true,
		MaintenanceInterval: time.Minute,
		BufferMaxBytes:      32 * 1024,
		BufferMaxDelay:      time.Second,
	}

	if calls != 1 || acquired != want {
		t.Errorf("acquisition = (%d, %+v); want (1, %+v)",
			calls, acquired, want)
	}

	result.Logger.Debug("filtered record")
	result.Logger.Info("accepted record")

	if err := result.Cleanup(); err != nil {
		t.Fatal(err)
	}

	data, writes, closes := backend.snapshot()

	if writes != 1 || closes != 1 {
		t.Errorf("writes=%d, closes=%d; want 1, 1",
			writes, closes)
	}

	if !bytes.Contains([]byte(data), []byte(`"msg":"accepted record"`)) {
		t.Error("accepted record missing")
	}

	if bytes.Contains([]byte(data), []byte("filtered record")) {
		t.Error("filtered record reached backend")
	}
}

func TestLoggerBackend_AcquisitionFailure(t *testing.T) {
	fault := errors.New("backend acquisition failed")
	calls := 0

	result, err := newLogger(
		Config{
			Console: &ConsoleConfig{},
			File: &FileConfig{
				Filename: "service.log",
			},
		},
		io.Discard,
		func(filesink.Config) (filesink.Backend, error) {
			calls++
			return nil, fault
		},
	)

	if !errors.Is(err, fault) {
		t.Errorf("initialization error = %v; want %v", err, fault)
	}

	if result != nil {
		t.Error("partially initialized result returned")
	}

	if calls != 1 {
		t.Errorf("acquisition calls = %d; want 1", calls)
	}
}

func TestLoggerBackend_DisabledFileSink(t *testing.T) {
	for _, config := range []Config{
		{},
		{Console: &ConsoleConfig{}},
	} {
		result, err := newLogger(
			config,
			io.Discard,
			func(filesink.Config) (filesink.Backend, error) {
				t.Fatal("disabled file sink acquired a backend")
				return nil, nil
			},
		)
		if err != nil {
			t.Fatal(err)
		}

		if result == nil ||
			result.Logger == nil ||
			result.Cleanup == nil ||
			result.Diagnostics == nil {
			t.Fatal("expected complete logger result")
		}

		if result.File != nil {
			t.Error("disabled file sink returned file control")
		}

		if err := result.Cleanup(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLoggerBackend_IndependentInstances(t *testing.T) {
	first := &fakeFileBackend{}
	second := &fakeFileBackend{}

	newInstance := func(backend filesink.Backend) *Result {
		t.Helper()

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

		return result
	}

	firstResult := newInstance(first)
	secondResult := newInstance(second)

	firstResult.Logger.Info("first instance")

	if err := firstResult.Cleanup(); err != nil {
		t.Fatal(err)
	}

	secondResult.Logger.Info("second instance")

	if err := secondResult.Cleanup(); err != nil {
		t.Fatal(err)
	}

	firstData, firstWrites, firstCloses := first.snapshot()
	secondData, secondWrites, secondCloses := second.snapshot()

	if firstWrites != 1 || firstCloses != 1 ||
		secondWrites != 1 || secondCloses != 1 {
		t.Fatal("unexpected backend lifecycle calls")
	}

	if !bytes.Contains([]byte(firstData), []byte("first instance")) ||
		bytes.Contains([]byte(firstData), []byte("second instance")) {
		t.Error("first backend output is not isolated")
	}

	if !bytes.Contains([]byte(secondData), []byte("second instance")) ||
		bytes.Contains([]byte(secondData), []byte("first instance")) {
		t.Error("second backend output is not isolated")
	}
}

func TestLoggerBackend_WriteFailure(t *testing.T) {
	backend := &fakeFileBackend{
		writeErr: io.ErrShortWrite,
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

	record := slog.NewRecord(
		time.Now(),
		slog.LevelInfo,
		"failed record",
		0,
	)

	err = result.Logger.Handler().Handle(t.Context(), record)
	if !errors.Is(err, io.ErrShortWrite) {
		t.Errorf("handler error = %v; want io.ErrShortWrite", err)
	}

	if err := result.Cleanup(); !errors.Is(err, io.ErrShortWrite) {
		t.Errorf("cleanup error = %v; want io.ErrShortWrite", err)
	}

	data, writes, closes := backend.snapshot()

	if data != "" || writes != 1 || closes != 1 {
		t.Errorf("unexpected backend state: %q, %d, %d",
			data, writes, closes)
	}
}

func TestLoggerBackend_CloseFailure(t *testing.T) {
	fault := errors.New("backend close failed")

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

	if err := result.Cleanup(); !errors.Is(err, fault) {
		t.Errorf("cleanup error = %v; want %v", err, fault)
	}

	_, _, closes := backend.snapshot()

	if closes != 1 {
		t.Errorf("close calls = %d; want 1", closes)
	}
}
