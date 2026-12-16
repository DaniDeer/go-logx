package logx

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"

	"github.com/DaniDeer/go-logx/internal/testutil"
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
	dir := testutil.TempDir(t)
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
	path := testutil.TempDir(t)

	assertLoggerInitializationFailure(t, Config{
		File: &FileConfig{Filename: path},
	})
}

func TestLogger_FileAsParentDirectory(t *testing.T) {
	parent := filepath.Join(testutil.TempDir(t), "parent")

	if err := os.WriteFile(parent, []byte("file"), 0600); err != nil {
		t.Fatal(err)
	}

	assertLoggerInitializationFailure(t, Config{
		File: &FileConfig{Filename: filepath.Join(parent, "test.log")},
	})
}

func TestLogger_SymlinkParentRejected(t *testing.T) {
	dir := testutil.TempDir(t)

	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Errorf("close test root: %v", err)
		}
	})

	target := filepath.Join(dir, "target")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}

	const original = "existing log content\n"

	if err := os.WriteFile(
		filepath.Join(target, "existing.log"),
		[]byte(original),
		0o600,
	); err != nil {
		t.Fatal(err)
	}

	alias := filepath.Join(dir, "parent-link")

	if err := os.Symlink(target, alias); err != nil {
		// Windows may require additional privileges to create symlinks.
		const windowsPrivilegeNotHeld = syscall.Errno(1314)

		if runtime.GOOS == "windows" &&
			(errors.Is(err, fs.ErrPermission) ||
				errors.Is(err, windowsPrivilegeNotHeld)) {
			t.Skipf("symlink fixture unavailable: %v", err)
		}

		t.Fatal(err)
	}

	for _, name := range []string{"existing.log", "missing.log"} {
		t.Run(name, func(t *testing.T) {
			result, err := New(Config{
				File: &FileConfig{
					Filename: filepath.Join(alias, name),
				},
			})

			if result != nil {
				if result.Cleanup != nil {
					if cleanupErr := result.Cleanup(); cleanupErr != nil {
						t.Errorf("cleanup unexpected logger: %v", cleanupErr)
					}
				}
				t.Fatal("expected nil result for symbolic parent")
			}

			if !errors.Is(err, fs.ErrInvalid) {
				t.Fatalf("initialization error = %v; want fs.ErrInvalid", err)
			}

			var pathErr *fs.PathError
			if !errors.As(err, &pathErr) {
				t.Fatalf("initialization error lacks path context: %v", err)
			}

			if pathErr.Path != alias {
				t.Errorf("rejected path = %q; want %q", pathErr.Path, alias)
			}

			data, err := root.ReadFile(filepath.Join("target", "existing.log"))
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != original {
				t.Error("existing target content was modified")
			}

			_, err = root.Stat(filepath.Join("target", "missing.log"))
			if !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("unexpected missing target state: %v", err)
			}
		})
	}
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
