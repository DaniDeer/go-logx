package logx

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/DaniDeer/go-logx/internal/filesink"
)

// fakeFileBackend provides instance-local fault injection without
// depending on a filesystem or a concrete third-party backend.
type fakeFileBackend struct {
	mu sync.Mutex

	data       bytes.Buffer
	writeCalls int
	closeCalls int

	writeErr error
	closeErr error
}

var _ filesink.Backend = (*fakeFileBackend)(nil)

func (f *fakeFileBackend) Write(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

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

	logger, cleanup, err := newLogger(
		Config{
			File:      "service.log",
			FileLevel: slog.LevelInfo,
		},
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
		Filename:   "service.log",
		MaxBytes:   100 * 1024 * 1024,
		MaxBackups: 5,
		MaxAge:     30 * 24 * time.Hour,
		Compress:   true,
	}

	if calls != 1 || acquired != want {
		t.Errorf("acquisition = (%d, %+v); want (1, %+v)",
			calls, acquired, want)
	}

	logger.Debug("filtered record")
	logger.Info("accepted record")

	if err := cleanup(); err != nil {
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

	logger, cleanup, err := newLogger(
		Config{
			Console: true,
			File:    "service.log",
		},
		func(filesink.Config) (filesink.Backend, error) {
			calls++
			return nil, fault
		},
	)

	if !errors.Is(err, fault) {
		t.Errorf("initialization error = %v; want %v", err, fault)
	}

	if logger != nil || cleanup != nil {
		t.Error("partially initialized logger returned")
	}

	if calls != 1 {
		t.Errorf("acquisition calls = %d; want 1", calls)
	}
}

func TestLoggerBackend_DisabledFileSink(t *testing.T) {
	for _, config := range []Config{
		{},
		{Console: true},
	} {
		logger, cleanup, err := newLogger(
			config,
			func(filesink.Config) (filesink.Backend, error) {
				t.Fatal("disabled file sink acquired a backend")
				return nil, nil
			},
		)

		if err != nil {
			t.Fatal(err)
		}

		if logger == nil || cleanup == nil {
			t.Fatal("expected valid logger and cleanup")
		}

		if err := cleanup(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLoggerBackend_IndependentInstances(t *testing.T) {
	first := &fakeFileBackend{}
	second := &fakeFileBackend{}

	newInstance := func(
		backend filesink.Backend,
	) (*slog.Logger, Cleanup) {
		t.Helper()

		logger, cleanup, err := newLogger(
			Config{File: "test.log"},
			func(filesink.Config) (filesink.Backend, error) {
				return backend, nil
			},
		)
		if err != nil {
			t.Fatal(err)
		}

		return logger, cleanup
	}

	firstLogger, firstCleanup := newInstance(first)
	secondLogger, secondCleanup := newInstance(second)

	firstLogger.Info("first instance")

	if err := firstCleanup(); err != nil {
		t.Fatal(err)
	}

	secondLogger.Info("second instance")

	if err := secondCleanup(); err != nil {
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

	logger, cleanup, err := newLogger(
		Config{File: "test.log"},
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

	err = logger.Handler().Handle(t.Context(), record)
	if !errors.Is(err, io.ErrShortWrite) {
		t.Errorf("handler error = %v; want io.ErrShortWrite", err)
	}

	// Runtime error persistence is a later lifecycle contract.
	_ = cleanup()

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

	_, cleanup, err := newLogger(
		Config{File: "test.log"},
		func(filesink.Config) (filesink.Backend, error) {
			return backend, nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := cleanup(); !errors.Is(err, fault) {
		t.Errorf("cleanup error = %v; want %v", err, fault)
	}

	_, _, closes := backend.snapshot()

	if closes != 1 {
		t.Errorf("close calls = %d; want 1", closes)
	}
}
