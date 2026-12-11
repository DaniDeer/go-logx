package logx

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"testing"
	"testing/slogtest"
)

func TestMultiHandler_SlogConformance(t *testing.T) {
	for _, target := range []int{0, 1} {
		name := []string{"first", "second"}[target]

		t.Run(name, func(t *testing.T) {
			var outputs [2]bytes.Buffer

			slogtest.Run(
				t,
				func(t *testing.T) slog.Handler {
					t.Helper()

					for i := range outputs {
						outputs[i].Reset()
					}

					return NewMultiHandler(
						slog.NewJSONHandler(&outputs[0], nil),
						slog.NewJSONHandler(&outputs[1], nil),
					)
				},
				func(t *testing.T) map[string]any {
					t.Helper()

					var result map[string]any

					if err := json.Unmarshal(
						outputs[target].Bytes(),
						&result,
					); err != nil {
						t.Fatalf(
							"decode handler output: %v",
							err,
						)
					}

					return result
				},
			)
		})
	}
}

func TestMultiHandler_MixedOutputFormats(t *testing.T) {
	var textOutput bytes.Buffer
	var jsonOutput bytes.Buffer

	handler := NewMultiHandler(
		slog.NewTextHandler(&textOutput, nil),
		slog.NewJSONHandler(&jsonOutput, nil),
	)

	logger := slog.New(handler).
		With("service", "test-service").
		WithGroup("request").
		With("id", "request-1")

	logger.Info("request completed", "status", 200)

	expectedText := []string{
		"level=INFO",
		`msg="request completed"`,
		"service=test-service",
		"request.id=request-1",
		"request.status=200",
	}

	for _, expected := range expectedText {
		if !bytes.Contains(
			textOutput.Bytes(),
			[]byte(expected),
		) {
			t.Errorf(
				"text output missing %q",
				expected,
			)
		}
	}

	var result struct {
		Level   string `json:"level"`
		Message string `json:"msg"`
		Service string `json:"service"`
		Request struct {
			ID     string `json:"id"`
			Status int    `json:"status"`
		} `json:"request"`
	}

	if err := json.Unmarshal(
		jsonOutput.Bytes(),
		&result,
	); err != nil {
		t.Fatal(err)
	}

	if result.Level != "INFO" ||
		result.Message != "request completed" ||
		result.Service != "test-service" ||
		result.Request.ID != "request-1" ||
		result.Request.Status != 200 {
		t.Errorf("unexpected JSON output: %+v", result)
	}
}
