package logx

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLogger_ZeroValueConfig(t *testing.T) {
	result, err := New(Config{})
	if err != nil {
		t.Fatalf("initialize empty logger: %v", err)
	}

	if result == nil || result.Logger == nil || result.Cleanup == nil ||
		result.Diagnostics == nil || result.File != nil {
		t.Fatal("expected a complete no-op logger result")
	}

	ctx := context.Background()

	for _, level := range []slog.Level{
		slog.LevelDebug,
		slog.LevelInfo,
		slog.LevelWarn,
		slog.LevelError,
	} {
		if result.Logger.Enabled(ctx, level) {
			t.Errorf("empty logger enabled for level %v", level)
		}

		result.Logger.Log(ctx, level, "discarded event")
	}

	if err := result.Cleanup(); err != nil {
		t.Fatalf("cleanup empty logger: %v", err)
	}
}

func TestLogger_ExistingFilePreservation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "existing.log")

	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Errorf("close test root: %v", err)
		}
	})
	original := []byte("existing log content\n")

	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}

	result, err := New(Config{
		File: &FileConfig{Filename: path},
	})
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

	data, err := root.ReadFile("existing.log")
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != string(original) {
		t.Fatal("initialization modified existing file content")
	}

	result.Logger.Info("appended event")

	err = result.Cleanup()
	cleaned = true

	if err != nil {
		t.Fatalf("cleanup logger: %v", err)
	}

	data, err = root.ReadFile("existing.log")
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(string(data), string(original)) {
		t.Error("existing file content was not preserved")
	}

	if !strings.Contains(string(data), "appended event") {
		t.Error("new log record is missing")
	}
}

func TestLogger_DirectoryAsLogFile(t *testing.T) {
	path := t.TempDir()

	assertLoggerInitializationFailure(t, Config{
		File: &FileConfig{Filename: path},
	})
}

func TestLogger_FileAsParentDirectory(t *testing.T) {
	parent := filepath.Join(t.TempDir(), "parent")

	if err := os.WriteFile(parent, []byte("file"), 0600); err != nil {
		t.Fatal(err)
	}

	assertLoggerInitializationFailure(t, Config{
		File: &FileConfig{Filename: filepath.Join(parent, "test.log")},
	})
}

func assertLoggerInitializationFailure(t *testing.T, cfg Config) {
	t.Helper()

	result, err := New(cfg)

	if result != nil {
		if result.Cleanup != nil {
			t.Cleanup(func() {
				if err := result.Cleanup(); err != nil {
					t.Errorf("cleanup unexpected logger: %v", err)
				}
			})
		}
		t.Error("expected nil result after initialization failure")
	}
	if err == nil {
		t.Error("expected an initialization error")
	}
}
