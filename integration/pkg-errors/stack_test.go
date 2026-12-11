package integration_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/DaniDeer/go-logx/errx"
	pkgerrors "github.com/pkg/errors"
)

//go:noinline
func captureExternalError() (string, int, error) {
	_, file, line, _ := runtime.Caller(0)
	return file, line + 1, pkgerrors.New("external failure")
}

func requireExternalError(
	t *testing.T,
	err error,
) *errx.Error {
	t.Helper()

	structured, ok := err.(*errx.Error) //nolint:errorlint // Verify the exact wrapper type.

	if !ok {
		t.Fatalf("expected *errx.Error, got %T", err)
	}

	return structured
}

func renderExternalError(
	t *testing.T,
	err error,
) []errx.StackFrame {
	t.Helper()

	var output bytes.Buffer

	logger := slog.New(
		slog.NewJSONHandler(&output, nil),
	)

	logger.Error(
		"integration test",
		slog.Any("error", err),
	)

	var decoded struct {
		Error struct {
			Message    string            `json:"message"`
			StackTrace []errx.StackFrame `json:"stack_trace"`
		} `json:"error"`
	}

	if decodeErr := json.Unmarshal(
		output.Bytes(),
		&decoded,
	); decodeErr != nil {
		t.Fatalf("invalid JSON output: %v", decodeErr)
	}

	if decoded.Error.Message != err.Error() {
		t.Fatalf(
			"message = %q, want %q",
			decoded.Error.Message,
			err.Error(),
		)
	}

	if len(decoded.Error.StackTrace) == 0 {
		t.Fatalf(
			"external stack missing from JSON: %s",
			output.String(),
		)
	}

	if len(decoded.Error.StackTrace) > 32 {
		t.Fatal("stack frame budget exceeded")
	}

	if count := bytes.Count(
		output.Bytes(),
		[]byte(`"stack_trace":`),
	); count != 1 {
		t.Fatalf(
			"got %d stack_trace fields, want 1",
			count,
		)
	}

	return decoded.Error.StackTrace
}

func TestPkgErrors_OriginalStackPreserved(t *testing.T) {
	wantFile, wantLine, original := captureExternalError()

	wrapped := errx.Wrap(
		original,
		"request failed",
		"component", "database",
	)

	structured := requireExternalError(t, wrapped)

	if len(structured.StackFrames()) != 0 {
		t.Fatal("redundant native stack capture")
	}

	if !errors.Is(wrapped, original) {
		t.Fatal("original error identity lost")
	}

	frames := renderExternalError(t, wrapped)

	for _, frame := range frames {
		if frame.Function == "" ||
			frame.File == "" ||
			frame.Line <= 0 {
			t.Fatalf("invalid stack frame: %+v", frame)
		}
	}

	origin := frames[0]

	if !strings.HasSuffix(
		origin.Function,
		".captureExternalError",
	) {
		t.Fatalf(
			"unexpected stack origin: %+v",
			origin,
		)
	}

	if origin.File != wantFile {
		t.Fatalf(
			"origin file = %q, want %q",
			origin.File,
			wantFile,
		)
	}

	if origin.Line != wantLine {
		t.Fatalf(
			"origin line = %d, want %d",
			origin.Line,
			wantLine,
		)
	}
}

func TestPkgErrors_LinearEnrichment(t *testing.T) {
	_, _, original := captureExternalError()

	first := errx.With(
		original,
		"component", "database",
	)

	second := errx.Wrap(
		first,
		"query failed",
	)

	third := errx.With(
		second,
		"runtime.id", 42,
	)

	fourth := errx.Wrap(
		third,
		"request failed",
	)

	expected := renderExternalError(t, first)

	for _, root := range []error{
		first,
		second,
		third,
		fourth,
	} {
		structured := requireExternalError(t, root)

		if len(structured.StackFrames()) != 0 {
			t.Fatal("redundant native stack capture")
		}

		if !errors.Is(root, original) {
			t.Fatal("original error identity lost")
		}

		got := renderExternalError(t, root)

		if !reflect.DeepEqual(got, expected) {
			t.Fatalf(
				"external stack changed: %+v",
				got,
			)
		}
	}
}

func TestPkgErrors_NativeWrapperCompatibility(t *testing.T) {
	_, _, original := captureExternalError()

	native := fmt.Errorf(
		"native wrapper: %w",
		original,
	)

	wrapped := errx.Wrap(
		native,
		"request failed",
	)

	structured := requireExternalError(t, wrapped)

	if len(structured.StackFrames()) != 0 {
		t.Fatal("redundant native stack capture")
	}

	if !errors.Is(wrapped, original) {
		t.Fatal("original error identity lost")
	}

	if !errors.Is(wrapped, native) {
		t.Fatal("native wrapper identity lost")
	}

	frames := renderExternalError(t, wrapped)

	if !strings.HasSuffix(
		frames[0].Function,
		".captureExternalError",
	) {
		t.Fatalf(
			"unexpected stack origin: %+v",
			frames[0],
		)
	}
}
