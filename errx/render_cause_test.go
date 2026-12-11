package errx

import (
	"errors"
	"fmt"
	"testing"
)

func TestRenderCause_New(t *testing.T) {
	snapshot := buildRenderSnapshot(New("failure"))

	if snapshot.linearChild(0) != 1 {
		t.Fatal("native message leaf is missing")
	}

	if snapshot.diagnosticCause(0) != noRenderNode {
		t.Fatal("New must not expose a redundant cause")
	}
}

func TestRenderCause_Wrap(t *testing.T) {
	original := errors.New("original")

	snapshot := buildRenderSnapshot(
		Wrap(original, "wrapped"),
	)

	if snapshot.linearChild(0) != 1 {
		t.Fatal("native wrapper is missing")
	}

	if snapshot.diagnosticCause(0) != 2 {
		t.Fatal("technical wrapper was not skipped")
	}

	//nolint:errorlint // Verify the exact diagnostic cause identity.
	if snapshot.nodes[2].err != original {
		t.Fatal("original cause identity was lost")
	}
}

func TestRenderCause_With(t *testing.T) {
	original := errors.New("original")

	snapshot := buildRenderSnapshot(
		With(original, "component", "test"),
	)

	cause := snapshot.diagnosticCause(0)

	if cause != 1 {
		t.Fatal("With must retain its immediate cause")
	}

	//nolint:errorlint // Verify the exact diagnostic cause identity.
	if snapshot.nodes[cause].err != original {
		t.Fatal("original cause identity was lost")
	}
}

func TestRenderCause_WithNativeWrapper(t *testing.T) {
	original := errors.New("original")

	native := fmt.Errorf("native: %w", original)

	snapshot := buildRenderSnapshot(
		With(native, "component", "test"),
	)

	first := snapshot.diagnosticCause(0)

	if first != 1 {
		t.Fatal("native wrapper was incorrectly skipped")
	}

	//nolint:errorlint // Verify exact native wrapper identity.
	if snapshot.nodes[first].err != native {
		t.Fatal("native wrapper identity was lost")
	}

	second := snapshot.diagnosticCause(first)

	if second != 2 {
		t.Fatal("native cause was not preserved")
	}

	//nolint:errorlint // Verify the exact diagnostic cause identity.
	if snapshot.nodes[second].err != original {
		t.Fatal("original cause identity was lost")
	}
}

func TestRenderCause_MixedLinearChain(t *testing.T) {
	original := New("original")
	wrapped := Wrap(original, "wrapped")
	enriched := With(wrapped, "component", "test")
	outer := Wrap(enriched, "outer")

	snapshot := buildRenderSnapshot(outer)

	expected := []error{
		outer,
		enriched,
		wrapped,
		original,
	}

	index := 0

	for i, want := range expected {
		if index == noRenderNode {
			t.Fatalf("diagnostic chain ended at position %d", i)
		}

		//nolint:errorlint // Verify exact diagnostic chain identity.
		if snapshot.nodes[index].err != want {
			t.Fatalf("unexpected diagnostic node at position %d", i)
		}

		index = snapshot.diagnosticCause(index)
	}

	if index != noRenderNode {
		t.Fatal("unexpected redundant diagnostic cause")
	}
}

func TestRenderCause_MultiErrorBoundary(t *testing.T) {
	for _, tt := range []struct {
		name string
		join func(...error) error
	}{
		{name: "native", join: errors.Join},
		{name: "errx", join: Join},
	} {
		t.Run(tt.name, func(t *testing.T) {
			joined := tt.join(
				errors.New("first"),
				errors.New("second"),
			)

			for _, root := range []error{
				Wrap(joined, "batch failed"),
				With(joined, "batch.id", 42),
			} {
				snapshot := buildRenderSnapshot(root)

				cause := snapshot.diagnosticCause(0)

				if cause == noRenderNode {
					t.Fatal("multi-error cause is missing")
				}

				node := snapshot.nodes[cause]

				if !node.multi {
					t.Fatal("expected multi-error boundary")
				}

				//nolint:errorlint // Verify exact aggregate identity.
				if node.err != joined {
					t.Fatal("aggregate identity was lost")
				}

				if len(node.children) != 2 {
					t.Fatal("independent branches were lost")
				}

				if snapshot.diagnosticCause(cause) != noRenderNode {
					t.Fatal("multi-error must not select an arbitrary branch")
				}
			}
		})
	}
}

func TestRenderCause_UnknownOrigin(t *testing.T) {
	original := errors.New("original")

	root := &Error{
		err: original,
	}

	snapshot := buildRenderSnapshot(root)

	if snapshot.diagnosticCause(0) != 1 {
		t.Fatal("unknown origin lost its native child")
	}
}

func TestRenderCause_InvalidIndex(t *testing.T) {
	snapshot := buildRenderSnapshot(New("failure"))

	for _, index := range []int{
		noRenderNode,
		-2,
		len(snapshot.nodes),
		len(snapshot.nodes) + 1,
	} {
		if snapshot.linearChild(index) != noRenderNode {
			t.Fatal("invalid index produced a native child")
		}

		if snapshot.diagnosticCause(index) != noRenderNode {
			t.Fatal("invalid index produced a diagnostic cause")
		}
	}
}

func TestRenderCause_TruncatedTechnicalWrapper(t *testing.T) {
	root := Wrap(
		errors.New("original"),
		"wrapped",
	)

	for range maxTraversalDepth - 2 {
		root = &snapshotTestLink{next: root}
	}

	snapshot := buildRenderSnapshot(root)

	if !snapshot.incomplete() {
		t.Fatal("expected truncated snapshot")
	}

	index := maxTraversalDepth - 2

	if snapshot.linearChild(index) != maxTraversalDepth-1 {
		t.Fatal("expected captured technical wrapper")
	}

	if snapshot.diagnosticCause(index) != noRenderNode {
		t.Fatal("diagnostic navigation escaped the snapshot")
	}
}

func TestRenderCause_Cycle(t *testing.T) {
	root := &snapshotTestLink{}
	root.next = root

	snapshot := buildRenderSnapshot(root)

	if !snapshot.incomplete() {
		t.Fatal("expected incomplete cyclic snapshot")
	}

	if snapshot.diagnosticCause(0) != noRenderNode {
		t.Fatal("diagnostic navigation reconstructed a cycle")
	}
}
