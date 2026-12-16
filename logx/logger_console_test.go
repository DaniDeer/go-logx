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

	result, err := newLogger(
		Config{
			Console: &ConsoleConfig{
				JSON:      true,
				Level:     slog.LevelDebug,
				AddSource: true,
			},
			File: &FileConfig{
				Filename:  "test.log",
				Level:     slog.LevelWarn,
				AddSource: true,
			},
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

	result.Logger.Debug("console only")
	result.Logger.Warn("shared record")

	if err := result.Cleanup(); err != nil {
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

			result, err := newLogger(
				Config{
					Console: &ConsoleConfig{
						JSON: true,
					},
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

			derived := result.Logger.With("component", "derived")

			result.Logger.Info("before cleanup")

			for range 3 {
				if err := result.Cleanup(); !errors.Is(err, fault) {
					t.Fatalf("cleanup = %v; want %v", err, fault)
				}
			}

			for _, instance := range []*slog.Logger{
				result.Logger,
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

	result, err := newLogger(
		Config{
			Console: &ConsoleConfig{},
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

	result.Logger.Debug("filtered")
	result.Logger.Info("before cleanup")

	for range 3 {
		if err := result.Cleanup(); err != nil {
			t.Fatal(err)
		}
	}

	result.Logger.Info("after cleanup")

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

	result, err := newLogger(
		Config{
			Console: &ConsoleConfig{},
			File: &FileConfig{
				Filename: "test.log",
			},
		},
		writer,
		func(filesink.Config) (filesink.Backend, error) {
			return nil, fault
		},
	)

	if !errors.Is(err, fault) {
		t.Errorf("initialization error = %v; want %v", err, fault)
	}

	if result != nil {
		t.Error("partially initialized result returned")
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

func TestLoggerConsole_IndependentSourceConfiguration(t *testing.T) {
	tests := []struct {
		name          string
		consoleSource bool
		fileSource    bool
	}{
		{
			name: "both disabled",
		},
		{
			name:          "console only",
			consoleSource: true,
		},
		{
			name:       "file only",
			fileSource: true,
		},
		{
			name:          "both enabled",
			consoleSource: true,
			fileSource:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writer := &borrowedConsoleWriter{}
			backend := &fakeFileBackend{}

			result, err := newLogger(
				Config{
					Console: &ConsoleConfig{
						JSON:      true,
						AddSource: tt.consoleSource,
					},
					File: &FileConfig{
						Filename:  "test.log",
						AddSource: tt.fileSource,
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

			result.Logger.Info("source configuration")

			if err := result.Cleanup(); err != nil {
				t.Fatal(err)
			}

			fileData, _, _ := backend.snapshot()

			outputs := []struct {
				name       string
				data       string
				wantSource bool
			}{
				{"console", writer.String(), tt.consoleSource},
				{"file", fileData, tt.fileSource},
			}

			for _, output := range outputs {
				var record map[string]any

				if err := json.Unmarshal([]byte(output.data), &record); err != nil {
					t.Fatalf("%s: %v", output.name, err)
				}

				_, exists := record["source"]

				if exists != output.wantSource {
					t.Errorf("%s source presence = %t; want %t",
						output.name, exists, output.wantSource)
				}
			}
		})
	}
}
