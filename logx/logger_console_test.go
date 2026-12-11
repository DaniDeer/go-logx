package logx

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/DaniDeer/go-logx/internal/filesink"
)

type borrowedConsoleWriter struct {
	bytes.Buffer

	closeCalls int
}

func (w *borrowedConsoleWriter) Close() error {
	w.closeCalls++
	return nil
}

func TestLoggerConsole_ConfigurationMapping(t *testing.T) {
	writer := &borrowedConsoleWriter{}
	backend := &fakeFileBackend{}

	logger, cleanup, err := newLoggerWithDependencies(
		Config{
			Console:     true,
			ConsoleJSON: true,
			Level:       slog.LevelDebug,
			AddSource:   true,
			File:        "test.log",
			FileLevel:   slog.LevelWarn,
			DefaultAttrs: []slog.Attr{
				slog.String("service", "factory-test"),
			},
			Build: &BuildInfo{
				Version: "test-version",
				Commit:  "test-commit",
				Date:    "test-date",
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

	logger.Debug("console only")
	logger.Warn("shared record")

	if err := cleanup(); err != nil {
		t.Fatal(err)
	}

	fileData, writes, closes := backend.snapshot()

	if writes != 1 || closes != 1 {
		t.Errorf("file writes=%d, closes=%d; want 1, 1",
			writes, closes)
	}

	if writer.closeCalls != 0 {
		t.Error("cleanup closed borrowed console writer")
	}

	outputs := []struct {
		name     string
		data     string
		messages []string
	}{
		{
			name:     "console",
			data:     writer.String(),
			messages: []string{"console only", "shared record"},
		},
		{
			name:     "file",
			data:     fileData,
			messages: []string{"shared record"},
		},
	}

	for _, output := range outputs {
		t.Run(output.name, func(t *testing.T) {
			lines := strings.Split(
				strings.TrimSuffix(output.data, "\n"),
				"\n",
			)

			if len(lines) != len(output.messages) {
				t.Fatalf("record count = %d; want %d",
					len(lines), len(output.messages))
			}

			for i, line := range lines {
				var record struct {
					Message string `json:"msg"`
					Service string `json:"service"`
					Source  struct {
						File string `json:"file"`
						Line int    `json:"line"`
					} `json:"source"`
					Build struct {
						Version string `json:"version"`
						Commit  string `json:"commit"`
						Date    string `json:"date"`
						Go      string `json:"go"`
					} `json:"build"`
				}

				if err := json.Unmarshal([]byte(line), &record); err != nil {
					t.Fatal(err)
				}

				if record.Message != output.messages[i] {
					t.Errorf("message = %q; want %q",
						record.Message, output.messages[i])
				}

				if record.Service != "factory-test" {
					t.Errorf("service = %q", record.Service)
				}

				if record.Source.File == "" || record.Source.Line <= 0 {
					t.Error("missing source metadata")
				}

				if record.Build.Version != "test-version" ||
					record.Build.Commit != "test-commit" ||
					record.Build.Date != "test-date" ||
					record.Build.Go == "" {
					t.Errorf("unexpected build metadata: %+v",
						record.Build)
				}
			}
		})
	}
}

func TestLoggerConsole_BorrowedOwnershipAfterCleanup(t *testing.T) {
	for _, fault := range []error{
		nil,
		errors.New("file cleanup failed"),
	} {
		name := "successful file cleanup"
		if fault != nil {
			name = "failed file cleanup"
		}

		t.Run(name, func(t *testing.T) {
			writer := &borrowedConsoleWriter{}
			backend := &fakeFileBackend{
				closeErr: fault,
			}

			logger, cleanup, err := newLoggerWithDependencies(
				Config{
					Console:     true,
					ConsoleJSON: true,
					File:        "test.log",
				},
				writer,
				func(filesink.Config) (filesink.Backend, error) {
					return backend, nil
				},
			)
			if err != nil {
				t.Fatal(err)
			}

			derived := logger.With("component", "derived")

			logger.Info("before cleanup")

			for range 3 {
				if err := cleanup(); !errors.Is(err, fault) {
					t.Fatalf("cleanup = %v; want %v", err, fault)
				}
			}

			for _, instance := range []*slog.Logger{
				logger,
				derived,
			} {
				record := slog.NewRecord(
					time.Now(),
					slog.LevelInfo,
					"after cleanup",
					0,
				)

				err := instance.Handler().Handle(
					t.Context(),
					record,
				)

				if !errors.Is(err, fs.ErrClosed) {
					t.Errorf("handler error = %v; want fs.ErrClosed",
						err)
				}
			}

			output := writer.String()

			if got := strings.Count(output, `"msg":"before cleanup"`); got != 1 {
				t.Errorf("pre-cleanup console records = %d; want 1", got)
			}

			if got := strings.Count(output, `"msg":"after cleanup"`); got != 2 {
				t.Errorf("post-cleanup console records = %d; want 2", got)
			}

			if !strings.Contains(output, `"component":"derived"`) {
				t.Error("derived logger attributes missing")
			}

			_, writes, closes := backend.snapshot()

			if writes != 1 || closes != 1 {
				t.Errorf("file writes=%d, closes=%d; want 1, 1",
					writes, closes)
			}

			if writer.closeCalls != 0 {
				t.Errorf("borrowed writer closes = %d; want 0",
					writer.closeCalls)
			}
		})
	}
}

func TestLoggerConsole_ConsoleOnlyLifecycle(t *testing.T) {
	writer := &borrowedConsoleWriter{}

	logger, cleanup, err := newLoggerWithDependencies(
		Config{
			Console: true,
			Level:   slog.LevelInfo,
		},
		writer,
		func(filesink.Config) (filesink.Backend, error) {
			t.Fatal("console-only logger acquired a file backend")
			return nil, nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	logger.Debug("filtered")
	logger.Info("before cleanup")

	for range 3 {
		if err := cleanup(); err != nil {
			t.Fatal(err)
		}
	}

	logger.Info("after cleanup")

	output := writer.String()

	for _, expected := range []string{
		`msg="before cleanup"`,
		`msg="after cleanup"`,
	} {
		if !strings.Contains(output, expected) {
			t.Errorf("missing %q in console output", expected)
		}
	}

	if strings.Contains(output, "filtered") {
		t.Error("filtered record reached console")
	}

	if writer.closeCalls != 0 {
		t.Error("cleanup closed borrowed writer")
	}
}

func TestLoggerConsole_AcquisitionFailurePreservesWriter(t *testing.T) {
	writer := &borrowedConsoleWriter{}
	fault := errors.New("file acquisition failed")

	logger, cleanup, err := newLoggerWithDependencies(
		Config{
			Console: true,
			File:    "test.log",
		},
		writer,
		func(filesink.Config) (filesink.Backend, error) {
			return nil, fault
		},
	)

	if !errors.Is(err, fault) {
		t.Errorf("initialization error = %v; want %v", err, fault)
	}

	if logger != nil || cleanup != nil {
		t.Error("partially initialized logger returned")
	}

	if writer.closeCalls != 0 {
		t.Error("initialization failure closed borrowed writer")
	}

	if writer.Len() != 0 {
		t.Error("initialization unexpectedly emitted console records")
	}

	if _, err := writer.WriteString("caller retains ownership"); err != nil {
		t.Fatal(err)
	}
}
