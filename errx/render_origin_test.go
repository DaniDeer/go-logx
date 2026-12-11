package errx

import (
	"errors"
	"fmt"
	"testing"
)

func TestErrorOrigin_Constructors(t *testing.T) {
	original := errors.New("original")

	for _, tt := range []struct {
		name string
		err  error
		want errorOrigin
	}{
		{
			name: "new",
			err:  New("failure"),
			want: originNew,
		},
		{
			name: "wrap",
			err:  Wrap(original, "wrapped"),
			want: originWrap,
		},
		{
			name: "with",
			err:  With(original, "component", "test"),
			want: originWith,
		},
		{
			name: "with native wrapper",
			err: With(
				fmt.Errorf("native: %w", original),
			),
			want: originWith,
		},
		{
			name: "with structured error",
			err:  With(New("structured")),
			want: originWith,
		},
		{
			name: "wrap multi-error",
			err: Wrap(
				errors.Join(original, errors.New("second")),
				"batch failed",
			),
			want: originWrap,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := requireExactError(t, tt.err)

			if got.origin != tt.want {
				t.Fatalf(
					"origin = %v, want %v",
					got.origin,
					tt.want,
				)
			}
		})
	}
}

func TestErrorOrigin_Unknown(t *testing.T) {
	root := &Error{
		err: errors.New("internal"),
	}

	if root.origin != originUnknown {
		t.Fatalf("unexpected default origin: %v", root.origin)
	}
}

func TestErrorOrigin_EnrichmentPreservesOriginal(t *testing.T) {
	original := requireExactError(t, New("original"))

	wrapped := requireExactError(
		t,
		Wrap(original, "wrapped"),
	)

	enriched := requireExactError(
		t,
		With(wrapped, "component", "test"),
	)

	if original.origin != originNew {
		t.Fatal("original origin was modified")
	}

	if wrapped.origin != originWrap {
		t.Fatal("wrapper origin was modified")
	}

	if enriched.origin != originWith {
		t.Fatal("unexpected enrichment origin")
	}

	if !errors.Is(enriched, original) {
		t.Fatal("original error identity lost")
	}

	if !errors.Is(enriched, wrapped) {
		t.Fatal("wrapper identity lost")
	}

	//nolint:errorlint // Verify the exact immediate unwrap identity.
	if enriched.Unwrap() != wrapped {
		t.Fatal("immediate unwrap identity changed")
	}

	if enriched.Error() != wrapped.Error() {
		t.Fatal("enrichment changed the error message")
	}
}

func TestErrorOrigin_NilEnrichment(t *testing.T) {
	if Wrap(nil, "wrapped") != nil {
		t.Fatal("Wrap must preserve nil")
	}

	if With(nil, "component", "test") != nil {
		t.Fatal("With must preserve nil")
	}
}
