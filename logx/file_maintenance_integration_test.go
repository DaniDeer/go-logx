package logx_test

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DaniDeer/go-logx/internal/testutil"
	"github.com/DaniDeer/go-logx/logx"
)

const maintenanceFilename = "application.log"
const maintenanceArchiveDir = "." + maintenanceFilename + ".filesink"

func maintenanceLogger(t *testing.T, policy logx.FilePolicy) (*logx.Result, *os.Root) {
	t.Helper()

	return maintenanceLoggerWithPolicy(t, &policy)
}

func maintenanceLoggerWithPolicy(t *testing.T, policy *logx.FilePolicy) (*logx.Result, *os.Root) {
	t.Helper()
	dir := testutil.TempDir(t)
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	})
	result, err := logx.New(logx.Config{File: &logx.FileConfig{Filename: filepath.Join(dir, maintenanceFilename), Policy: policy}})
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
	return result, root
}

// Archive paths follow the documented go-filesink storage namespace.
func maintenanceSegments(t *testing.T, root *os.Root) []string {
	t.Helper()
	entries, err := fs.ReadDir(root.FS(), maintenanceArchiveDir)
	if err != nil {
		t.Fatal(err)
	}
	var segments []string
	for _, entry := range entries {
		if entry.Name() == "format" && entry.Type().IsRegular() {
			continue
		}
		if !entry.IsDir() {
			t.Fatalf("unexpected archive entry: %q", entry.Name())
		}
		segments = append(segments, filepath.Join(maintenanceArchiveDir, entry.Name()))
	}
	return segments
}

func maintenanceRead(t *testing.T, root *os.Root, path string) []byte {
	t.Helper()
	data, err := root.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func maintenanceRotate(t *testing.T, result *logx.Result, count int) {
	t.Helper()
	for i := range count {
		result.Logger.Info("archive record", "sequence", i, "payload", strings.Repeat("x", 600))
		if err := result.File.Rotate(); err != nil {
			t.Fatal(err)
		}
	}
}

func maintenanceNoFailures(t *testing.T, result *logx.Result) {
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

func maintenanceAssertCompressed(t *testing.T, root *os.Root, segment string, want []byte) {
	t.Helper()
	data := maintenanceRead(t, root, filepath.Join(segment, "raw.gz"))
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := io.ReadAll(reader)
	closeErr := reader.Close()
	if err := errors.Join(err, closeErr); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(decoded, want) {
		t.Fatal("compression changed record bytes")
	}
	records := decodeIntegrationRecords(t, decoded)
	if len(records) != 1 {
		t.Fatalf("record count = %d; want 1", len(records))
	}
	assertIntegrationValue(t, records[0], "msg", "archive record")
	for _, name := range []string{"raw", "raw.gz.tmp"} {
		if _, err := root.Stat(filepath.Join(segment, name)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("unexpected %s state: %v", name, err)
		}
	}
}

func TestFileMaintenanceIntegration_Compression(t *testing.T) {
	result, root := maintenanceLogger(t, logx.FilePolicy{Compression: true, Buffer: logx.BufferPolicy{MaxBytes: 8192}})
	maintenanceRotate(t, result, 2)
	segments := maintenanceSegments(t, root)
	if len(segments) != 2 {
		t.Fatalf("archives = %d; want 2", len(segments))
	}
	original := make([][]byte, len(segments))
	for i, segment := range segments {
		original[i] = maintenanceRead(t, root, filepath.Join(segment, "raw"))
	}
	result.Logger.Info("pending active record")
	if err := result.File.Maintain(); err != nil {
		t.Fatal(err)
	}
	if len(maintenanceRead(t, root, maintenanceFilename)) != 0 {
		t.Fatal("maintenance flushed active buffer")
	}
	for i, segment := range segments {
		maintenanceAssertCompressed(t, root, segment, original[i])
	}
	if err := result.Cleanup(); err != nil {
		t.Fatal(err)
	}
	records := decodeIntegrationRecords(t, maintenanceRead(t, root, maintenanceFilename))
	if len(records) != 1 {
		t.Fatalf("active records = %d; want 1", len(records))
	}
	assertIntegrationValue(t, records[0], "msg", "pending active record")
	maintenanceNoFailures(t, result)
}

func TestFileMaintenanceIntegration_Retention(t *testing.T) {
	for _, tt := range []struct {
		name   string
		policy logx.RetentionPolicy
		want   int
	}{
		{"count", logx.RetentionPolicy{MaxBackups: 2}, 2},
		{"bytes", logx.RetentionPolicy{MaxTotalBytes: 1024}, 1},
		{"age", logx.RetentionPolicy{MaxAge: 50 * time.Millisecond}, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			result, root := maintenanceLogger(t, logx.FilePolicy{Retention: tt.policy})
			maintenanceRotate(t, result, 3)
			before := maintenanceSegments(t, root)
			if len(before) != 3 {
				t.Fatalf("archives before maintenance = %d; want 3", len(before))
			}
			original := make(map[string][]byte, len(before))
			for _, segment := range before {
				original[segment] = maintenanceRead(t, root, filepath.Join(segment, "raw"))
			}
			result.Logger.Info("active record")
			active := maintenanceRead(t, root, maintenanceFilename)
			if tt.policy.MaxAge > 0 {
				// All rotations have finished; allow every archive to exceed MaxAge.
				time.Sleep(2 * tt.policy.MaxAge)
			}
			if err := result.File.Maintain(); err != nil {
				t.Fatal(err)
			}
			after := maintenanceSegments(t, root)
			if len(after) != tt.want {
				t.Fatalf("archives after maintenance = %d; want %d", len(after), tt.want)
			}
			var total int64
			for _, segment := range after {
				data := maintenanceRead(t, root, filepath.Join(segment, "raw"))
				if want, ok := original[segment]; !ok || !bytes.Equal(data, want) {
					t.Fatal("retention changed surviving archive bytes")
				}
				total += int64(len(data))
			}
			if tt.policy.MaxTotalBytes > 0 && total > tt.policy.MaxTotalBytes {
				t.Errorf("retained bytes = %d; limit %d", total, tt.policy.MaxTotalBytes)
			}
			if !bytes.Equal(active, maintenanceRead(t, root, maintenanceFilename)) {
				t.Fatal("maintenance changed active file")
			}
			if err := result.Cleanup(); err != nil {
				t.Fatal(err)
			}
			maintenanceNoFailures(t, result)
		})
	}
}

func TestFileMaintenanceIntegration_NoFinalMaintenance(t *testing.T) {
	result, root := maintenanceLogger(t, logx.FilePolicy{Compression: true, Retention: logx.RetentionPolicy{MaxBackups: 1}})
	maintenanceRotate(t, result, 2)
	before := maintenanceSegments(t, root)
	if len(before) != 2 {
		t.Fatalf("archives = %d; want 2", len(before))
	}
	if err := result.Cleanup(); err != nil {
		t.Fatal(err)
	}
	after := maintenanceSegments(t, root)
	if len(after) != 2 {
		t.Fatalf("cleanup changed archive count: %d", len(after))
	}
	for i, segment := range after {
		if segment != before[i] {
			t.Fatal("cleanup changed archive inventory")
		}
		_ = maintenanceRead(t, root, filepath.Join(segment, "raw"))
		if _, err := root.Stat(filepath.Join(segment, "raw.gz")); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("unexpected gzip state: %v", err)
		}
	}
	maintenanceNoFailures(t, result)
}

func TestFileMaintenanceIntegration_Managed(t *testing.T) {
	result, root := maintenanceLogger(t, logx.FilePolicy{Compression: true, Maintenance: logx.MaintenancePolicy{Interval: 20 * time.Millisecond}})
	maintenanceRotate(t, result, 1)
	segments := maintenanceSegments(t, root)
	if len(segments) != 1 {
		t.Fatalf("archives = %d; want 1", len(segments))
	}
	segment := segments[0]
	// Observe completed publication, not a particular scheduler interleaving.
	// Do not call Maintain: only the backend worker can perform compression.
	deadline := time.NewTimer(5 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		_, err := root.Stat(filepath.Join(segment, "raw.gz"))
		if err == nil {
			break
		}
		if !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
		select {
		case <-deadline.C:
			t.Fatal("scheduled compression not observed within test timeout")
		case <-ticker.C:
		}
	}
	// Join the worker before inspecting the final archive state.
	if err := result.Cleanup(); err != nil {
		t.Fatal(err)
	}
	data := maintenanceRead(t, root, filepath.Join(segment, "raw.gz"))
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := io.ReadAll(reader)
	if err := errors.Join(err, reader.Close()); err != nil {
		t.Fatal(err)
	}
	records := decodeIntegrationRecords(t, decoded)
	if len(records) != 1 {
		t.Fatalf("record count = %d; want 1", len(records))
	}
	assertIntegrationValue(t, records[0], "msg", "archive record")
	assertIntegrationValue(t, records[0], "sequence", float64(0))
	assertIntegrationValue(t, records[0], "payload", strings.Repeat("x", 600))
	for _, name := range []string{"raw", "raw.gz.tmp"} {
		if _, err := root.Stat(filepath.Join(segment, name)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("unexpected %s state: %v", name, err)
		}
	}
	maintenanceNoFailures(t, result)
}
