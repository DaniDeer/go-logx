package errx

import (
	"errors"
	"fmt"
	"io"
	"testing"
)

type operationError struct {
	operation string
	cause     error
}

func (e *operationError) Error() string {
	return e.operation + ": " + e.cause.Error()
}

func (e *operationError) Unwrap() error {
	return e.cause
}

func TestCompatibility_MixedErrorChain(t *testing.T) {
	original := &operationError{
		operation: "read",
		cause:     io.ErrUnexpectedEOF,
	}

	transport := fmt.Errorf("transport: %w", original)

	connection := Wrap(
		transport,
		"connection failed",
		"protocol", "tcp",
	)

	enriched := With(
		connection,
		"runtime.id", 42,
	)

	result := fmt.Errorf("service failed: %w", enriched)

	if !errors.Is(result, io.ErrUnexpectedEOF) {
		t.Error("sentinel error was lost")
	}

	if !errors.Is(result, original) {
		t.Error("original error identity was lost")
	}

	var target *operationError

	if !errors.As(result, &target) {
		t.Fatal("typed error was not found")
	}

	if target != original {
		t.Error("typed error identity was not preserved")
	}

	//nolint:errorlint // The contract requires exact immediate cause identity.
	if errors.Unwrap(enriched) != connection {
		t.Error("enrichment did not preserve immediate cause")
	}

	if enriched.Error() != connection.Error() {
		t.Error("enrichment changed the error message")
	}

	want := "service failed: connection failed: transport: read: unexpected EOF"

	if result.Error() != want {
		t.Errorf("got %q, want %q", result.Error(), want)
	}
}

func TestCompatibility_NestedJoin(t *testing.T) {
	first := errors.New("first failure")
	second := errors.New("second failure")
	third := errors.New("third failure")

	native := errors.Join(first, second)
	nested := Join(native, third)

	result := Wrap(
		nested,
		"batch failed",
		"operation", "cleanup",
	)

	for _, target := range []error{first, second, third} {
		if !errors.Is(result, target) {
			t.Errorf("error branch lost: %v", target)
		}
	}

	var multi *MultiError

	if !errors.As(result, &multi) {
		t.Fatal("nested multi-error was not found")
	}

	children := multi.Unwrap()

	if len(children) != 2 {
		t.Fatalf("got %d children, want 2", len(children))
	}

	//nolint:errorlint // The contract requires exact child identity and order.
	if children[0] != native || children[1] != third {
		t.Error("nested branch identity or order changed")
	}
}

func TestCompatibility_NativeJoinOfStructuredErrors(t *testing.T) {
	first := errors.New("first failure")
	second := errors.New("second failure")

	left := Wrap(first, "left branch", "branch", "left")
	right := With(second, "branch", "right")

	result := errors.Join(left, right)

	if !errors.Is(result, first) {
		t.Error("left branch was lost")
	}

	if !errors.Is(result, second) {
		t.Error("right branch was lost")
	}

	var structured *Error

	if !errors.As(result, &structured) {
		t.Fatal("structured error was not found")
	}

	//nolint:errorlint // The contract requires exact first-match identity.
	if error(structured) != left {
		t.Error("native first-match traversal was not preserved")
	}
}

func TestCompatibility_NilContracts(t *testing.T) {
	if Wrap(nil, "message", "key", "value") != nil {
		t.Error("Wrap converted nil into a non-nil error")
	}

	if With(nil, "key", "value") != nil {
		t.Error("With converted nil into a non-nil error")
	}

	if Join(nil, nil) != nil {
		t.Error("Join converted nil inputs into a non-nil error")
	}
}
