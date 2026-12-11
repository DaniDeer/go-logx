package errx

import (
	"errors"
	"log/slog"
	"testing"
)

func TestError_AttributeOwnership(t *testing.T) {
	err := New("operation failed", "operation", "connect")

	var structured *Error

	if !errors.As(err, &structured) {
		t.Fatal("expected structured error")
	}

	attrs := structured.Attrs()

	if len(attrs) != 1 {
		t.Fatalf("got %d attributes, want 1", len(attrs))
	}

	attrs[0] = slog.String("modified", "value")

	got := structured.Attrs()
	want := slog.String("operation", "connect")

	if len(got) != 1 || !got[0].Equal(want) {
		t.Fatal("attribute accessor exposed internal state")
	}
}

func TestError_StackFrameOwnership(t *testing.T) {
	err := New("operation failed")

	var structured *Error

	if !errors.As(err, &structured) {
		t.Fatal("expected structured error")
	}

	frames := structured.StackFrames()

	if len(frames) == 0 {
		t.Fatal("expected captured stack frames")
	}

	original := frames[0]

	frames[0] = StackFrame{
		Function: "modified",
		File:     "modified.go",
		Line:     999,
	}

	got := structured.StackFrames()

	if len(got) == 0 || got[0] != original {
		t.Fatal("stack frame accessor exposed internal state")
	}
}

func TestError_StackTraceOwnership(t *testing.T) {
	err := New("operation failed")

	var structured *Error

	if !errors.As(err, &structured) {
		t.Fatal("expected structured error")
	}

	trace := structured.StackTrace()

	if len(trace) == 0 {
		t.Fatal("expected captured stack trace")
	}

	original := trace[0]

	trace[0] = StackFrame{
		Function: "modified",
		File:     "modified.go",
		Line:     999,
	}

	got := structured.StackTrace()

	if len(got) == 0 || got[0] != original {
		t.Fatal("stack trace accessor exposed internal state")
	}
}

func TestMultiError_ChildOwnership(t *testing.T) {
	first := errors.New("first failure")
	second := errors.New("second failure")
	replacement := errors.New("replacement")

	err := Join(first, second)

	var multi *MultiError

	if !errors.As(err, &multi) {
		t.Fatal("expected multi-error")
	}

	children := multi.Unwrap()

	if len(children) != 2 {
		t.Fatalf("got %d children, want 2", len(children))
	}

	children[0] = replacement

	if !errors.Is(err, first) {
		t.Error("original error branch was lost")
	}

	if !errors.Is(err, second) {
		t.Error("second error branch was lost")
	}

	if errors.Is(err, replacement) {
		t.Error("replacement changed internal error state")
	}

	got := multi.Unwrap()

	//nolint:errorlint // Defensive copying must preserve exact child identity.
	if len(got) != 2 || got[0] != first || got[1] != second {
		t.Error("unwrap exposed internal child slice")
	}
}
