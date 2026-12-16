package logx_test

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/DaniDeer/go-logx/internal/testutil"
	"github.com/DaniDeer/go-logx/logx"
)

func TestFileRotationIntegration_RecordIntegrity(t *testing.T) {
	const (
		filename   = "application.log"
		archiveDir = "." + filename + ".filesink"
		records    = 1000
		threshold  = 16 * 1024
	)
	segmentName := regexp.MustCompile(`^[0-9]{20}-[0-9]{8}T[0-9]{6}\.[0-9]{9}Z$`)
	payload := func(i int) string {
		return strings.Repeat("x", 100+i%300)
	}
	for _, tt := range []struct {
		name   string
		buffer int
	}{
		{"direct", 0},
		{"buffered", 8192},
	} {
		t.Run(tt.name, func(t *testing.T) {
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
			result, err := logx.New(logx.Config{File: &logx.FileConfig{
				Filename: filepath.Join(dir, filename),
				Policy: &logx.FilePolicy{
					Rotation: logx.RotationPolicy{MaxBytes: threshold},
					Buffer:   logx.BufferPolicy{MaxBytes: tt.buffer},
				},
			}})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := result.Cleanup(); err != nil {
					t.Error(err)
				}
			})
			for i := range records {
				result.Logger.Info("rotation record", "sequence", i, "payload", payload(i))
			}
			if err := result.Cleanup(); err != nil {
				t.Fatal(err)
			}
			got := result.Diagnostics.Snapshot()
			if got.Console.Enabled || !got.File.Enabled {
				t.Errorf("unexpected component configuration: %+v", got)
			}
			for _, history := range []logx.FailureHistory{got.Console.Delivery, got.File.Delivery, got.File.BufferedDelivery, got.File.Maintenance} {
				if history.Count != 0 || history.First != nil || history.Last != nil {
					t.Errorf("unexpected failure history: %+v", history)
				}
			}
			// fs.ReadDir returns entries in filename order. Fixed-width sequence
			// prefixes in the documented archive namespace preserve rotation order.
			entries, err := fs.ReadDir(root.FS(), archiveDir)
			if err != nil {
				t.Fatal(err)
			}
			var paths []string
			for _, entry := range entries {
				if entry.Name() == "format" && entry.Type().IsRegular() {
					continue
				}
				if !entry.IsDir() || !segmentName.MatchString(entry.Name()) {
					t.Fatalf("unexpected archive entry: %q", entry.Name())
				}
				paths = append(paths, filepath.Join(archiveDir, entry.Name(), "raw"))
			}
			if len(paths) < 2 {
				t.Fatalf("expected multiple rotations, found %d archives", len(paths))
			}
			paths = append(paths, filename)
			next := 0
			for _, path := range paths {
				data, err := root.ReadFile(path)
				if err != nil {
					t.Fatalf("read %s: %v", path, err)
				}
				if len(data) == 0 || len(data) > threshold {
					t.Fatalf("segment %s: unexpected size %d", path, len(data))
				}
				if !bytes.HasSuffix(data, []byte("\n")) {
					t.Fatalf("segment %s: missing final record delimiter", path)
				}
				// Decode each file independently, never concatenate fragments.
				decoded := decodeIntegrationRecords(t, data)
				for _, record := range decoded {
					if next >= records {
						t.Fatalf("unexpected extra record in %s", path)
					}
					assertIntegrationValue(t, record, "msg", "rotation record")
					assertIntegrationValue(t, record, "sequence", float64(next))
					assertIntegrationValue(t, record, "payload", payload(next))
					next++
				}
			}
			if next != records {
				t.Fatalf("record count = %d; want %d", next, records)
			}
			t.Logf("verified %d records across %d segments (%d buffer bytes)", next, len(paths), tt.buffer)
		})
	}
}
