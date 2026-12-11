package errx

import (
	"errors"
	"io"
	"log/slog"
	"reflect"
	"sync"
	"testing"
)

func TestError_ConcurrentEnrichment(t *testing.T) {
	const (
		workers    = 16
		iterations = 64
	)

	original := Wrap(
		io.ErrUnexpectedEOF,
		"connection failed",
		"operation", "read",
		"protocol", "tcp",
	)

	var structured *Error

	if !errors.As(original, &structured) {
		t.Fatal("expected structured error")
	}

	originalAttrs := structured.Attrs()
	originalFrames := structured.StackFrames()

	if len(originalAttrs) == 0 || len(originalFrames) == 0 {
		t.Fatal("expected attributes and stack frames")
	}

	secondary := errors.New("secondary failure")
	joined := Join(original, secondary)

	var multi *MultiError

	if !errors.As(joined, &multi) {
		t.Fatal("expected multi-error")
	}

	start := make(chan struct{})
	var wg sync.WaitGroup

	for worker := range workers {
		wg.Go(func() {
			<-start

			for iteration := range iterations {
				enriched := With(
					original,
					"worker", worker,
					"iteration", iteration,
				)

				if !errors.Is(enriched, io.ErrUnexpectedEOF) {
					t.Error("sentinel error was lost")
				}

				want := []slog.Attr{
					slog.Int("worker", worker),
					slog.Int("iteration", iteration),
					slog.String("operation", "read"),
					slog.String("protocol", "tcp"),
				}

				if got := Attrs(enriched); !reflect.DeepEqual(got, want) {
					t.Errorf("got %v, want %v", got, want)
				}

				attrs := structured.Attrs()
				attrs[0] = slog.String("modified", "value")

				frames := structured.StackFrames()
				frames[0] = StackFrame{}

				trace := structured.StackTrace()
				trace[0] = StackFrame{}

				children := multi.Unwrap()
				children[0] = secondary

				if !errors.Is(joined, original) {
					t.Error("original error branch was lost")
				}
			}
		})
	}

	close(start)
	wg.Wait()

	if got := structured.Attrs(); !reflect.DeepEqual(got, originalAttrs) {
		t.Error("concurrent access modified original attributes")
	}

	if got := structured.StackFrames(); !reflect.DeepEqual(got, originalFrames) {
		t.Error("concurrent access modified original stack frames")
	}

	children := multi.Unwrap()

	//nolint:errorlint // Concurrent access must preserve exact child identity.
	if len(children) != 2 || children[0] != original || children[1] != secondary {
		t.Error("concurrent access modified error composition")
	}
}
