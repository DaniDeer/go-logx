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

	if got != (DiagnosticSnapshot{}) {
		t.Errorf("unexpected zero-value diagnostics: %+v", got)
	}
}

func TestDiagnostics_PublicFactory(t *testing.T) {
	result, err := New(Config{})
	if err != nil {
		t.Fatal(err)
	}

	if result == nil ||
		result.Logger == nil ||
		result.Cleanup == nil ||
		result.Diagnostics == nil {
		t.Fatal("public factory returned incomplete result")
	}

	if result.File != nil {
		t.Error("disabled file output returned file control")
	}

	result.Logger.Info("disabled output")

	got := result.Diagnostics.Snapshot()

	if got != (DiagnosticSnapshot{}) {
		t.Errorf("unexpected disabled-sink diagnostics: %+v", got)
	}

	if err := result.Cleanup(); err != nil {
		t.Fatal(err)
	}
}

func TestDiagnostics_EnabledComponents(t *testing.T) {
	for _, tc := range []struct {
		name    string
		console bool
		file    bool
	}{
		{name: "disabled"},
		{name: "console only", console: true},
		{name: "file only", file: true},
		{name: "both", console: true, file: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			backend := &fakeFileBackend{}

			var config Config

			if tc.console {
				config.Console = &ConsoleConfig{}
			}

			if tc.file {
				config.File = &FileConfig{
					Filename: "test.log",
				}
			}

			result, err := newLogger(
				config,
				io.Discard,
				func(filesink.Config) (filesink.Backend, error) {
					return backend, nil
				},
			)
			if err != nil {
				t.Fatal(err)
			}

			result.Logger.Info("successful delivery")

			want := DiagnosticSnapshot{
				Console: ConsoleDiagnostics{
					Enabled: tc.console,
				},
				File: FileDiagnostics{
					Enabled: tc.file,
				},
			}

			got := result.Diagnostics.Snapshot()

			if got != want {
				t.Errorf("diagnostics = %+v; want %+v", got, want)
			}

			if (result.File != nil) != tc.file {
				t.Error("incorrect file control availability")
			}

			if err := result.Cleanup(); err != nil {
				t.Fatal(err)
			}

			after := result.Diagnostics.Snapshot()

			if after != want {
				t.Errorf("cleanup changed diagnostics: %+v", after)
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

	result.Logger.Info("first failure")

	initial := result.Diagnostics.Snapshot()

	if initial.Console.Delivery.Count != 0 ||
		initial.File.Delivery.Count != 1 ||
		!errors.Is(initial.File.Delivery.First, first) ||
		!errors.Is(initial.File.Delivery.Last, first) {
		t.Errorf("unexpected first diagnostic snapshot: %+v", initial)
	}

	writer.fault = consoleFault

	backend.mu.Lock()
	backend.writeErr = last
	backend.mu.Unlock()

	result.Logger.With("component", "derived").
		WithGroup("runtime").
		Warn("second failure")

	got := result.Diagnostics.Snapshot()

	if got.Console.Delivery.Count != 1 ||
		!errors.Is(got.Console.Delivery.First, consoleFault) ||
		!errors.Is(got.Console.Delivery.Last, consoleFault) {
		t.Errorf("unexpected console diagnostics: %+v", got.Console)
	}

	if got.File.Delivery.Count != 2 ||
		!errors.Is(got.File.Delivery.First, first) ||
		!errors.Is(got.File.Delivery.Last, last) {
		t.Errorf("unexpected file diagnostics: %+v", got.File)
	}

	if got.File.BufferedDelivery != (FailureHistory{}) ||
		got.File.Maintenance != (FailureHistory{}) {
		t.Error("handler failures affected backend diagnostics")
	}

	if initial.File.Delivery.Count != 1 ||
		!errors.Is(initial.File.Delivery.Last, first) {
		t.Error("later observations changed earlier snapshot")
	}

	got.File.Delivery.Count = 0
	got.File.Delivery.First = nil
	got.Console.Enabled = false

	current := result.Diagnostics.Snapshot()

	if current.File.Delivery.Count != 2 ||
		!errors.Is(current.File.Delivery.First, first) ||
		!current.Console.Enabled {
		t.Error("snapshot mutation affected diagnostic state")
	}

	completed := result.Cleanup()

	for _, fault := range []error{consoleFault, first, last} {
		if !errors.Is(completed, fault) {
			t.Errorf("cleanup lost diagnostic cause %v: %v",
				fault, completed)
		}
	}
}

func TestDiagnostics_PostCleanupObservation(t *testing.T) {
	backend := &fakeFileBackend{}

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

	result.Logger.Info("successful delivery")

	if err := result.Cleanup(); err != nil {
		t.Fatal(err)
	}

	before := result.Diagnostics.Snapshot()

	record := slog.NewRecord(
		time.Now(),
		slog.LevelInfo,
		"post-cleanup delivery",
		0,
	)

	err = result.Logger.Handler().Handle(t.Context(), record)
	if !errors.Is(err, fs.ErrClosed) {
		t.Fatalf("handler error = %v; want fs.ErrClosed", err)
	}

	after := result.Diagnostics.Snapshot()

	if before.File.Delivery.Count != 0 {
		t.Error("unexpected pre-cleanup errors")
	}

	if !after.File.Enabled ||
		after.File.Delivery.Count != 1 ||
		!errors.Is(after.File.Delivery.First, fs.ErrClosed) ||
		!errors.Is(after.File.Delivery.Last, fs.ErrClosed) {
		t.Errorf("unexpected post-cleanup diagnostics: %+v", after)
	}

	if err := result.Cleanup(); err != nil {
		t.Errorf("later observation changed completed cleanup: %v", err)
	}
}

func TestDiagnostics_FactoryFailure(t *testing.T) {
	fault := errors.New("backend acquisition failed")

	result, err := newLogger(
		Config{
			File: &FileConfig{
				Filename: "test.log",
			},
		},
		io.Discard,
		func(filesink.Config) (filesink.Backend, error) {
			return nil, fault
		},
	)

	if !errors.Is(err, fault) {
		t.Errorf("initialization error = %v; want %v", err, fault)
	}

	if result != nil {
		t.Error("failed factory returned partial initialization")
	}
}

func TestDiagnostics_IndependentFactories(t *testing.T) {
	fault := errors.New("isolated delivery failure")

	open := func(writeErr error) *Result {
		t.Helper()

		backend := &fakeFileBackend{
			writeErr: writeErr,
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

		return result
	}

	first := open(fault)
	second := open(nil)

	first.Logger.Info("failed delivery")
	second.Logger.Info("successful delivery")

	if got := first.Diagnostics.Snapshot().File.Delivery; got.Count != 1 ||
		!errors.Is(got.First, fault) {
		t.Errorf("unexpected first diagnostics: %+v", got)
	}

	if got := second.Diagnostics.Snapshot().File.Delivery; got.Count != 0 {
		t.Errorf("first factory affected second: %+v", got)
	}

	if err := first.Cleanup(); !errors.Is(err, fault) {
		t.Errorf("first cleanup = %v; want %v", err, fault)
	}

	if err := second.Cleanup(); err != nil {
		t.Fatal(err)
	}
}

// diagnosticFileBackend supplies backend-owned diagnostic snapshots
// without reproducing the backend's failure observation mechanisms.
type diagnosticFileBackend struct {
	fakeFileBackend

	delivery    filesink.FailureHistory
	maintenance filesink.FailureHistory
}

var _ filesink.Backend = (*diagnosticFileBackend)(nil)

func (b *diagnosticFileBackend) DeliveryDiagnostics() filesink.FailureHistory {
	return b.delivery
}

func (b *diagnosticFileBackend) MaintenanceDiagnostics() filesink.FailureHistory {
	return b.maintenance
}

func TestDiagnostics_BackendFailureDomains(t *testing.T) {
	deliveryFirst := errors.New("first buffered delivery failure")
	deliveryLast := errors.New("last buffered delivery failure")

	maintenanceFirst := errors.New("first maintenance failure")
	maintenanceLast := errors.New("last maintenance failure")

	backend := &diagnosticFileBackend{
		delivery: filesink.FailureHistory{
			Count: 3,
			First: deliveryFirst,
			Last:  deliveryLast,
		},
		maintenance: filesink.FailureHistory{
			Count: 2,
			First: maintenanceFirst,
			Last:  maintenanceLast,
		},
	}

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

	result.Logger.Info("successful handler delivery")

	want := DiagnosticSnapshot{
		Console: ConsoleDiagnostics{
			Enabled: true,
		},
		File: FileDiagnostics{
			Enabled: true,
			BufferedDelivery: FailureHistory{
				Count: 3,
				First: deliveryFirst,
				Last:  deliveryLast,
			},
			Maintenance: FailureHistory{
				Count: 2,
				First: maintenanceFirst,
				Last:  maintenanceLast,
			},
		},
	}

	got := result.Diagnostics.Snapshot()

	if got != want {
		t.Errorf("diagnostics = %+v; want %+v", got, want)
	}

	got.File.BufferedDelivery = FailureHistory{}
	got.File.Maintenance = FailureHistory{}

	if current := result.Diagnostics.Snapshot(); current != want {
		t.Error("snapshot mutation affected backend diagnostics")
	}

	completed := result.Cleanup()

	for _, fault := range []error{
		deliveryFirst,
		deliveryLast,
		maintenanceFirst,
		maintenanceLast,
	} {
		if !errors.Is(completed, fault) {
			t.Errorf("cleanup lost backend diagnostic cause %v: %v",
				fault, completed)
		}
	}

	if after := result.Diagnostics.Snapshot(); after != want {
		t.Errorf("cleanup changed backend diagnostics: %+v", after)
	}

	if err := result.Cleanup(); !errors.Is(err, completed) {
		t.Errorf("cleanup did not preserve completed result: %v", err)
	}
}
