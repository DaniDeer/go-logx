package console

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

type borrowedWriter struct {
	bytes.Buffer

	closeCalls int
}

func (w *borrowedWriter) Close() error {
	w.closeCalls++
	return nil
}

func TestConsole_JSON(t *testing.T) {
	writer := &borrowedWriter{}

	handler := New(writer, Config{
		JSON:  true,
		Level: slog.LevelInfo,
	})

	logger := slog.New(handler).With(
		"service", "console-test",
	)

	logger.Debug("filtered")
	logger.Info("accepted", "count", 42)

	var record struct {
		Message string `json:"msg"`
		Level   string `json:"level"`
		Service string `json:"service"`
		Count   int    `json:"count"`
	}

	if err := json.Unmarshal(writer.Bytes(), &record); err != nil {
		t.Fatal(err)
	}

	if record.Message != "accepted" ||
		record.Level != "INFO" ||
		record.Service != "console-test" ||
		record.Count != 42 {
		t.Errorf("unexpected JSON record: %+v", record)
	}

	if writer.closeCalls != 0 {
		t.Error("console closed a borrowed writer")
	}
}

func TestConsole_Text(t *testing.T) {
	var output bytes.Buffer

	logger := slog.New(New(&output, Config{
		Level: slog.LevelWarn,
	}))

	logger.Info("filtered")
	logger.Warn("accepted", "count", 42)

	text := output.String()

	for _, expected := range []string{
		"level=WARN",
		"msg=accepted",
		"count=42",
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("missing %q in %q", expected, text)
		}
	}

	if strings.Contains(text, "filtered") {
		t.Error("filtered record reached console")
	}
}

func TestConsole_SourceConfiguration(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		name := "disabled"
		if enabled {
			name = "enabled"
		}

		t.Run(name, func(t *testing.T) {
			var output bytes.Buffer

			logger := slog.New(New(&output, Config{
				JSON:      true,
				AddSource: enabled,
			}))

			logger.Info("source test")

			var record map[string]any

			if err := json.Unmarshal(output.Bytes(), &record); err != nil {
				t.Fatal(err)
			}

			source, present := record["source"]

			if present != enabled {
				t.Fatalf("source present = %t; want %t",
					present, enabled)
			}

			if enabled {
				group, ok := source.(map[string]any)
				if !ok {
					t.Fatalf("unexpected source: %v", source)
				}

				for _, key := range []string{
					"function",
					"file",
					"line",
				} {
					if _, exists := group[key]; !exists {
						t.Errorf("source missing %q", key)
					}
				}
			}
		})
	}
}

func TestConsole_IndependentWriters(t *testing.T) {
	var first bytes.Buffer
	var second bytes.Buffer

	firstLogger := slog.New(New(&first, Config{}))
	secondLogger := slog.New(New(&second, Config{}))

	firstLogger.Info("first instance")
	secondLogger.Info("second instance")

	if !strings.Contains(first.String(), "first instance") ||
		strings.Contains(first.String(), "second instance") {
		t.Error("first console output is not isolated")
	}

	if !strings.Contains(second.String(), "second instance") ||
		strings.Contains(second.String(), "first instance") {
		t.Error("second console output is not isolated")
	}
}
