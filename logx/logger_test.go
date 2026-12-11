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
	logger, cleanup, err := New(Config{})
	if err != nil {
		t.Fatalf("initialize empty logger: %v", err)
	}

	if logger == nil || cleanup == nil {
		t.Fatal("expected a valid logger and cleanup function")
	}

	ctx := context.Background()

	for _, level := range []slog.Level{
		slog.LevelDebug,
		slog.LevelInfo,
		slog.LevelWarn,
		slog.LevelError,
	} {
		if logger.Enabled(ctx, level) {
			t.Errorf("empty logger enabled for level %v", level)
		}

		logger.Log(ctx, level, "discarded event")
	}

	if err := cleanup(); err != nil {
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

	logger, cleanup, err := New(Config{
		File: path,
	})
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

	data, err := root.ReadFile("existing.log")
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != string(original) {
		t.Fatal("initialization modified existing file content")
	}

	logger.Info("appended event")

	err = cleanup()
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
	t.Skip("LF-01: deferred until GLX-06 go-filesink integration")
	path := t.TempDir()

	assertLoggerInitializationFailure(t, Config{
		File: path,
	})
}

func TestLogger_FileAsParentDirectory(t *testing.T) {
	t.Skip("LF-01: deferred until GLX-06 go-filesink integration")
	parent := filepath.Join(t.TempDir(), "parent")

	if err := os.WriteFile(parent, []byte("file"), 0600); err != nil {
		t.Fatal(err)
	}

	assertLoggerInitializationFailure(t, Config{
		File: filepath.Join(parent, "test.log"),
	})
}

func assertLoggerInitializationFailure(t *testing.T, cfg Config) {
	t.Helper()

	logger, cleanup, err := New(cfg)

	if cleanup != nil {
		t.Cleanup(func() {
			if err := cleanup(); err != nil {
				t.Errorf("cleanup unexpected logger: %v", err)
			}
		})
	}

	if err == nil {
		t.Error("expected an initialization error")
	}

	if logger != nil {
		t.Error("expected nil logger after initialization failure")
	}

	if cleanup != nil {
		t.Error("expected nil cleanup after initialization failure")
	}
}
