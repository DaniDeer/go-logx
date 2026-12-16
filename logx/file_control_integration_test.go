package logx_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/DaniDeer/go-logx/internal/testutil"
	"github.com/DaniDeer/go-logx/logx"
)

func TestFileControlIntegration_Lifecycle(t *testing.T) {
	dir := testutil.TempDir(t)
	const filename = "application.log"
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	})

	result, err := logx.New(logx.Config{File: &logx.FileConfig{
		Filename: filepath.Join(dir, filename),
		Policy:   &logx.FilePolicy{Buffer: logx.BufferPolicy{MaxBytes: 8192}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := result.Cleanup(); err != nil {
			t.Error(err)
		}
	})
	if result.File == nil {
		t.Fatal("missing file control")
	}

	readActive := func() []byte {
		t.Helper()
		data, err := root.ReadFile(filename)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	assertEmpty := func() {
		t.Helper()
		if data := readActive(); len(data) != 0 {
			t.Fatalf("expected empty active file, got %q", data)
		}
	}
	assertMessages := func(want ...string) {
		t.Helper()
		records := decodeIntegrationRecords(t, readActive())
		if len(records) != len(want) {
			t.Fatalf("record count = %d; want %d", len(records), len(want))
		}
		for i, message := range want {
			assertIntegrationValue(t, records[i], "msg", message)
		}
	}
	assertNoFailures := func() {
		t.Helper()
		got := result.Diagnostics.Snapshot()
		if got.Console.Enabled || !got.File.Enabled {
			t.Errorf("unexpected component configuration: %+v", got)
		}
		for _, history := range []logx.FailureHistory{got.Console.Delivery, got.File.Delivery, got.File.BufferedDelivery, got.File.Maintenance} {
			if history.Count != 0 || history.First != nil || history.Last != nil {
				t.Errorf("unexpected failure history: %+v", history)
			}
		}
	}

	// Eager acquisition and buffered acknowledgment precede delivery.
	assertEmpty()
	result.Logger.Info("flush record")
	assertEmpty()
	if err := result.File.Flush(); err != nil {
		t.Fatal(err)
	}
	assertMessages("flush record")

	result.Logger.Info("sync record")
	assertMessages("flush record")
	if err := result.File.Sync(); err != nil {
		t.Fatal(err)
	}
	assertMessages("flush record", "sync record")

	result.Logger.Info("rotate record")
	assertMessages("flush record", "sync record")
	if err := result.File.Rotate(); err != nil {
		t.Fatal(err)
	}
	assertEmpty()
	if err := result.File.Maintain(); err != nil {
		t.Fatal(err)
	}
	assertEmpty()
	assertNoFailures()

	// Cleanup, rather than an explicit Flush, delivers the final record.
	result.Logger.Info("cleanup record")
	assertEmpty()
	if err := result.Cleanup(); err != nil {
		t.Fatal(err)
	}
	assertMessages("cleanup record")
	assertNoFailures()

	for _, operation := range []struct {
		name string
		call func() error
	}{
		{"Flush", result.File.Flush},
		{"Sync", result.File.Sync},
		{"Rotate", result.File.Rotate},
		{"Maintain", result.File.Maintain},
	} {
		t.Run(operation.name+"_after_cleanup", func(t *testing.T) {
			if err := operation.call(); !errors.Is(err, fs.ErrClosed) {
				t.Errorf("error = %v; want fs.ErrClosed", err)
			}
		})
	}
	if err := result.Cleanup(); err != nil {
		t.Fatalf("repeated cleanup: %v", err)
	}
	assertMessages("cleanup record")
}
