package errx

import (
	"errors"
	"log/slog"
	"reflect"
	"testing"
)

func TestEnrichment_IndependentBranches(t *testing.T) {
	original := New(
		"connection failed",
		"operation", "connect",
	)

	before := Attrs(original)

	first := With(original, "runtime.id", 42)
	second := With(original, "runtime.id", 84)

	if !errors.Is(first, original) {
		t.Error("first enrichment lost original error")
	}

	if !errors.Is(second, original) {
		t.Error("second enrichment lost original error")
	}

	if first.Error() != original.Error() {
		t.Error("first enrichment changed message")
	}

	if second.Error() != original.Error() {
		t.Error("second enrichment changed message")
	}

	firstWant := []slog.Attr{
		slog.Int("runtime.id", 42),
		slog.String("operation", "connect"),
	}

	secondWant := []slog.Attr{
		slog.Int("runtime.id", 84),
		slog.String("operation", "connect"),
	}

	if got := Attrs(first); !reflect.DeepEqual(got, firstWant) {
		t.Errorf("first branch: got %v, want %v", got, firstWant)
	}

	if got := Attrs(second); !reflect.DeepEqual(got, secondWant) {
		t.Errorf("second branch: got %v, want %v", got, secondWant)
	}

	if got := Attrs(original); !reflect.DeepEqual(got, before) {
		t.Error("enrichment modified original attributes")
	}
}

func TestEnrichment_OutermostPrecedence(t *testing.T) {
	original := New(
		"connection failed",
		"operation", "dial",
		"protocol", "tcp",
	)

	wrapped := Wrap(
		original,
		"runtime failed",
		"operation", "connect",
	)

	enriched := With(
		wrapped,
		"runtime.id", 42,
		"operation", "start",
	)

	want := []slog.Attr{
		slog.Int("runtime.id", 42),
		slog.String("operation", "start"),
		slog.String("protocol", "tcp"),
	}

	if got := Attrs(enriched); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	originalWant := []slog.Attr{
		slog.String("operation", "dial"),
		slog.String("protocol", "tcp"),
	}

	if got := Attrs(original); !reflect.DeepEqual(got, originalWant) {
		t.Error("outer enrichment modified original error")
	}
}

func TestEnrichment_InlineGroupPrecedence(t *testing.T) {
	original := New(
		"connection failed",
		"operation", "dial",
		"protocol", "tcp",
	)

	enriched := With(
		original,
		slog.Group("",
			slog.String("operation", "connect"),
			slog.Int("runtime.id", 42),
		),
	)

	want := []slog.Attr{
		slog.String("operation", "connect"),
		slog.Int("runtime.id", 42),
		slog.String("protocol", "tcp"),
	}

	if got := Attrs(enriched); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestEnrichment_ExtractedAttributeOwnership(t *testing.T) {
	original := New("failure", "key", "original")
	enriched := With(original, "layer", "outer")

	before := Attrs(enriched)
	extracted := Attrs(enriched)

	if len(extracted) != 2 {
		t.Fatalf("got %d attributes, want 2", len(extracted))
	}

	extracted[0] = slog.String("modified", "value")

	if got := Attrs(enriched); !reflect.DeepEqual(got, before) {
		t.Error("attribute extraction exposed internal state")
	}

	want := []slog.Attr{
		slog.String("key", "original"),
	}

	if got := Attrs(original); !reflect.DeepEqual(got, want) {
		t.Error("attribute extraction modified underlying error")
	}
}

func TestComposition_InputSliceOwnership(t *testing.T) {
	first := errors.New("first")
	second := errors.New("second")
	replacement := errors.New("replacement")

	input := []error{first, nil, second}
	joined := Join(input...)

	input[0] = replacement
	input[2] = nil

	if !errors.Is(joined, first) {
		t.Error("first branch was lost")
	}

	if !errors.Is(joined, second) {
		t.Error("second branch was lost")
	}

	if errors.Is(joined, replacement) {
		t.Error("joined error aliases caller input")
	}

	var multi *MultiError

	if !errors.As(joined, &multi) {
		t.Fatal("expected multi-error")
	}

	children := multi.Unwrap()

	if len(children) != 2 {
		t.Fatalf("got %d children, want 2", len(children))
	}

	//nolint:errorlint // Input ownership requires exact child identity and order.
	if children[0] != first || children[1] != second {
		t.Error("original branch order was not preserved")
	}
}
