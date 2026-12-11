package logx

import (
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// factoryRecords creates a logger through New, emits multiple records,
// releases its resources, and decodes the resulting JSON log file.
func factoryRecords(t *testing.T, cfg Config) []map[string]any {
	t.Helper()

	cfg.Console = false
	cfg.File = filepath.Join(t.TempDir(), "test.log")
	cfg.FileLevel = slog.LevelDebug

	logger, cleanup, err := New(cfg)
	if err != nil {
		t.Fatalf("initialize logger: %v", err)
	}

	cleaned := false

	t.Cleanup(func() {
		if !cleaned {
			if err := cleanup(); err != nil {
				t.Errorf("cleanup logger: %v", err)
			}
		}
	})

	logger.Debug("first record")
	logger.Info("second record")
	logger.Error("third record")

	err = cleanup()
	cleaned = true

	if err != nil {
		t.Fatalf("cleanup logger: %v", err)
	}

	data, err := os.ReadFile(cfg.File)
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}

	lines := strings.Split(
		strings.TrimSpace(string(data)),
		"\n",
	)

	expectedMessages := []string{
		"first record",
		"second record",
		"third record",
	}

	if len(lines) != len(expectedMessages) {
		t.Fatalf(
			"record count = %d; want %d",
			len(lines),
			len(expectedMessages),
		)
	}

	records := make([]map[string]any, 0, len(lines))

	for i, line := range lines {
		var record map[string]any

		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatalf("decode record %d: %v", i, err)
		}

		if got := record["msg"]; got != expectedMessages[i] {
			t.Errorf(
				"record %d message = %v; want %q",
				i,
				got,
				expectedMessages[i],
			)
		}

		records = append(records, record)
	}

	return records
}

func TestLogger_DefaultAttrsOnEveryRecord(t *testing.T) {
	records := factoryRecords(t, Config{
		DefaultAttrs: []slog.Attr{
			slog.String("service", "test-svc"),
			slog.String("region", "eu-west-1"),
		},
	})

	for i, record := range records {
		if got := record["service"]; got != "test-svc" {
			t.Errorf(
				"record %d service = %v; want test-svc",
				i,
				got,
			)
		}

		if got := record["region"]; got != "eu-west-1" {
			t.Errorf(
				"record %d region = %v; want eu-west-1",
				i,
				got,
			)
		}
	}
}

func TestLogger_NilDefaultAttrs(t *testing.T) {
	records := factoryRecords(t, Config{})

	for i, record := range records {
		if _, exists := record["service"]; exists {
			t.Errorf("record %d contains unexpected service", i)
		}
	}
}

func TestLogger_BuildInfoOnEveryRecord(t *testing.T) {
	info := BuildInfo{
		Version: "v1.2.3",
		Commit:  "abc123",
		Date:    "2024-01-15T10:00:00Z",
	}

	records := factoryRecords(t, Config{
		Build: &info,
	})

	for _, record := range records {
		assertBuildInfo(t, record, info)
	}
}

func TestLogger_NilBuildInfo(t *testing.T) {
	records := factoryRecords(t, Config{})

	for i, record := range records {
		if _, exists := record["build"]; exists {
			t.Errorf("record %d contains unexpected build info", i)
		}
	}
}

func TestLogger_DefaultAttrsAndBuildInfo(t *testing.T) {
	info := BuildInfo{
		Version: "v0.1.0",
		Commit:  "fff",
		Date:    "2024-01-01",
	}

	records := factoryRecords(t, Config{
		DefaultAttrs: []slog.Attr{
			slog.String("service", "svc"),
		},
		Build: &info,
	})

	for i, record := range records {
		if got := record["service"]; got != "svc" {
			t.Errorf(
				"record %d service = %v; want svc",
				i,
				got,
			)
		}

		assertBuildInfo(t, record, info)
	}
}

func assertBuildInfo(
	t *testing.T,
	record map[string]any,
	info BuildInfo,
) {
	t.Helper()

	build, ok := record["build"].(map[string]any)
	if !ok {
		t.Fatalf("missing build group: %v", record["build"])
	}

	expected := map[string]string{
		"version": info.Version,
		"commit":  info.Commit,
		"date":    info.Date,
		"go":      runtime.Version(),
	}

	for key, want := range expected {
		if got := build[key]; got != want {
			t.Errorf(
				"build.%s = %v; want %q",
				key,
				got,
				want,
			)
		}
	}
}
