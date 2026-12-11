package logx

import (
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"testing"
	"time"

	"github.com/DaniDeer/go-logx/internal/filesink"
)

func TestDiagnostics_ZeroValue(t *testing.T) {
	var diagnostics Diagnostics

	got := diagnostics.Snapshot()

	for _, sink := range []SinkDiagnostics{
		got.Console,
		got.File,
	} {
		if sink.Enabled || sink.Count != 0 ||
			sink.First != nil || sink.Last != nil {
			t.Errorf("unexpected zero-value diagnostics: %+v", sink)
		}
	}
}

func TestDiagnostics_PublicFactory(t *testing.T) {
	logger, cleanup, diagnostics, err := NewWithDiagnostics(Config{})
	if err != nil {
		t.Fatal(err)
	}

	if logger == nil || cleanup == nil || diagnostics == nil {
		t.Fatal("public factory returned incomplete result")
	}

	logger.Info("disabled output")

	got := diagnostics.Snapshot()

	if got.Console.Enabled || got.File.Enabled ||
		got.Console.Count != 0 || got.File.Count != 0 {
		t.Errorf("unexpected disabled-sink diagnostics: %+v", got)
	}

	if err := cleanup(); err != nil {
		t.Fatal(err)
	}
}

func TestDiagnostics_EnabledComponents(t *testing.T) {
	for _, tc := range []struct {
		name    string
		console bool
		file    string
	}{
		{name: "disabled"},
		{name: "console only", console: true},
		{name: "file only", file: "test.log"},
		{name: "both", console: true, file: "test.log"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			backend := &fakeFileBackend{}

			logger, cleanup, diagnostics, err :=
				newLoggerWithDiagnostics(
					Config{
						Console: tc.console,
						File:    tc.file,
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

			got := diagnostics.Snapshot()

			if got.Console.Enabled != tc.console {
				t.Error("incorrect console configuration state")
			}

			if got.File.Enabled != (tc.file != "") {
				t.Error("incorrect file configuration state")
			}

			if got.Console.Count != 0 || got.File.Count != 0 {
				t.Errorf("successful delivery changed diagnostics: %+v", got)
			}

			if err := cleanup(); err != nil {
				t.Fatal(err)
			}

			after := diagnostics.Snapshot()

			if after.Console.Enabled != got.Console.Enabled ||
				after.File.Enabled != got.File.Enabled {
				t.Error("cleanup changed configuration state")
			}
		})
	}
}

func TestDiagnostics_RuntimeFailureIsolation(t *testing.T) {
	consoleFault := errors.New("console delivery failed")
	first := errors.New("first file delivery failed")
	last := errors.New("last file delivery failed")

	writer := &observationConsoleWriter{}

	backend := &fakeFileBackend{
		writeErr: first,
	}

	logger, cleanup, diagnostics, err :=
		newLoggerWithDiagnostics(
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

	logger.Info("first failure")

	initial := diagnostics.Snapshot()

	if initial.Console.Count != 0 ||
		initial.File.Count != 1 ||
		!errors.Is(initial.File.First, first) ||
		!errors.Is(initial.File.Last, first) {
		t.Errorf("unexpected first diagnostic snapshot: %+v", initial)
	}

	writer.fault = consoleFault

	backend.mu.Lock()
	backend.writeErr = last
	backend.mu.Unlock()

	logger.With("component", "derived").
		WithGroup("runtime").
		Warn("second failure")

	got := diagnostics.Snapshot()

	if got.Console.Count != 1 ||
		!errors.Is(got.Console.First, consoleFault) ||
		!errors.Is(got.Console.Last, consoleFault) {
		t.Errorf("unexpected console diagnostics: %+v", got.Console)
	}

	if got.File.Count != 2 ||
		!errors.Is(got.File.First, first) ||
		!errors.Is(got.File.Last, last) {
		t.Errorf("unexpected file diagnostics: %+v", got.File)
	}

	if initial.File.Count != 1 ||
		!errors.Is(initial.File.Last, first) {
		t.Error("later observations changed earlier snapshot")
	}

	got.File.Count = 0
	got.File.First = nil
	got.Console.Enabled = false

	current := diagnostics.Snapshot()

	if current.File.Count != 2 ||
		!errors.Is(current.File.First, first) ||
		!current.Console.Enabled {
		t.Error("snapshot mutation affected diagnostic state")
	}

	completed := cleanup()

	for _, fault := range []error{consoleFault, first, last} {
		if !errors.Is(completed, fault) {
			t.Errorf("cleanup lost diagnostic cause %v: %v",
				fault, completed)
		}
	}
}

func TestDiagnostics_PostCleanupObservation(t *testing.T) {
	backend := &fakeFileBackend{}

	logger, cleanup, diagnostics, err :=
		newLoggerWithDiagnostics(
			Config{File: "test.log"},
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

	before := diagnostics.Snapshot()

	record := slog.NewRecord(
		time.Now(),
		slog.LevelInfo,
		"post-cleanup delivery",
		0,
	)

	err = logger.Handler().Handle(t.Context(), record)
	if !errors.Is(err, fs.ErrClosed) {
		t.Fatalf("handler error = %v; want fs.ErrClosed", err)
	}

	after := diagnostics.Snapshot()

	if before.File.Count != 0 {
		t.Error("unexpected pre-cleanup errors")
	}

	if !after.File.Enabled ||
		after.File.Count != 1 ||
		!errors.Is(after.File.First, fs.ErrClosed) ||
		!errors.Is(after.File.Last, fs.ErrClosed) {
		t.Errorf("unexpected post-cleanup diagnostics: %+v", after)
	}

	if err := cleanup(); err != nil {
		t.Errorf("later observation changed completed cleanup: %v", err)
	}
}

func TestDiagnostics_FactoryFailure(t *testing.T) {
	fault := errors.New("backend acquisition failed")

	logger, cleanup, diagnostics, err :=
		newLoggerWithDiagnostics(
			Config{File: "test.log"},
			io.Discard,
			func(filesink.Config) (filesink.Backend, error) {
				return nil, fault
			},
		)

	if !errors.Is(err, fault) {
		t.Errorf("initialization error = %v; want %v", err, fault)
	}

	if logger != nil || cleanup != nil || diagnostics != nil {
		t.Error("failed factory returned partial initialization")
	}
}

func TestDiagnostics_IndependentFactories(t *testing.T) {
	fault := errors.New("isolated delivery failure")

	open := func(writeErr error) (
		*slog.Logger,
		Cleanup,
		*Diagnostics,
	) {
		t.Helper()

		backend := &fakeFileBackend{
			writeErr: writeErr,
		}

		logger, cleanup, diagnostics, err :=
			newLoggerWithDiagnostics(
				Config{File: "test.log"},
				io.Discard,
				func(filesink.Config) (filesink.Backend, error) {
					return backend, nil
				},
			)
		if err != nil {
			t.Fatal(err)
		}

		return logger, cleanup, diagnostics
	}

	first, firstCleanup, firstDiagnostics := open(fault)
	second, secondCleanup, secondDiagnostics := open(nil)

	first.Info("failed delivery")
	second.Info("successful delivery")

	if got := firstDiagnostics.Snapshot().File; got.Count != 1 ||
		!errors.Is(got.First, fault) {
		t.Errorf("unexpected first diagnostics: %+v", got)
	}

	if got := secondDiagnostics.Snapshot().File; got.Count != 0 {
		t.Errorf("first factory affected second: %+v", got)
	}

	if err := firstCleanup(); !errors.Is(err, fault) {
		t.Errorf("first cleanup = %v; want %v", err, fault)
	}

	if err := secondCleanup(); err != nil {
		t.Fatal(err)
	}
}
