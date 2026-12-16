package logx

import (
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/DaniDeer/go-logx/internal/filesink"
	"github.com/DaniDeer/go-logx/internal/testutil"
)

// factoryRecords creates a logger through New, emits multiple records,
// releases its resources, and decodes the resulting JSON log file.
func factoryRecords(t *testing.T, cfg Config) []map[string]any {
	t.Helper()

	filename := filepath.Join(testutil.TempDir(t), "test.log")

	cfg.Console = nil
	cfg.File = &FileConfig{
		Filename: filename,
		Level:    slog.LevelDebug,
	}

	result, err := New(cfg)
	if err != nil {
		t.Fatalf("initialize logger: %v", err)
	}

	cleaned := false

	t.Cleanup(func() {
		if !cleaned {
			if err := result.Cleanup(); err != nil {
				t.Errorf("cleanup logger: %v", err)
			}
		}
	})

	result.Logger.Debug("first record")
	result.Logger.Info("second record")
	result.Logger.Error("third record")

	err = result.Cleanup()
	cleaned = true

	if err != nil {
		t.Fatalf("cleanup logger: %v", err)
	}

	data, err := os.ReadFile(filename) //nolint:gosec // G304: path is confined to t.TempDir with a constant filename.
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

func TestLogger_ConfigurationOwnership(t *testing.T) {
	writer := &borrowedConsoleWriter{}
	backend := &fakeFileBackend{}

	policy := DefaultFilePolicy()

	info := BuildInfo{
		Version: "original-version",
		Commit:  "original-commit",
		Date:    "original-date",
	}

	wantInfo := info

	config := Config{
		Console: &ConsoleConfig{
			JSON:      true,
			Level:     slog.LevelInfo,
			AddSource: true,
		},
		File: &FileConfig{
			Filename: "original.log",
			Level:    slog.LevelInfo,
			Policy:   &policy,
		},
		DefaultAttrs: []slog.Attr{
			slog.String("service", "original-service"),
		},
		Build: &info,
	}

	var acquired filesink.Config

	result, err := newLogger(
		config,
		writer,
		func(settings filesink.Config) (filesink.Backend, error) {
			acquired = settings

			return backend, nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := result.Cleanup(); err != nil {
			t.Error(err)
		}
	})

	wantAcquired := acquired

	// Mutating caller-owned configuration after initialization
	// must not change the initialized logger.
	*config.Console = ConsoleConfig{
		Level: slog.LevelError,
	}

	*config.File = FileConfig{
		Filename:  "changed.log",
		Level:     slog.LevelError,
		AddSource: true,
	}

	policy = FilePolicy{}

	config.DefaultAttrs[0] = slog.String(
		"service",
		"changed-service",
	)

	info = BuildInfo{
		Version: "changed-version",
		Commit:  "changed-commit",
		Date:    "changed-date",
	}

	result.Logger.Debug("filtered record")
	result.Logger.Info("original configuration")

	if err := result.Cleanup(); err != nil {
		t.Fatal(err)
	}

	if acquired != wantAcquired {
		t.Error("caller mutation changed acquired backend configuration")
	}

	fileData, writes, closes := backend.snapshot()

	if writes != 1 || closes != 1 {
		t.Errorf("file writes=%d, closes=%d; want 1, 1",
			writes, closes)
	}

	outputs := []struct {
		name       string
		data       string
		wantSource bool
	}{
		{"console", writer.String(), true},
		{"file", fileData, false},
	}

	for _, output := range outputs {
		t.Run(output.name, func(t *testing.T) {
			var record map[string]any

			if err := json.Unmarshal([]byte(output.data), &record); err != nil {
				t.Fatal(err)
			}

			if got := record["msg"]; got != "original configuration" {
				t.Errorf("unexpected message: %v", got)
			}

			if got := record["service"]; got != "original-service" {
				t.Errorf("caller mutation changed default attributes: %v", got)
			}

			if _, exists := record["source"]; exists != output.wantSource {
				t.Error("caller mutation changed source configuration")
			}

			assertBuildInfo(t, record, wantInfo)
		})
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
