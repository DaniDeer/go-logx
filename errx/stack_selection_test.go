package errx

import (
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"
)

type selectionTestLink struct {
	next   error
	frames []StackFrame
}

func (*selectionTestLink) Error() string {
	return "stack selection link"
}

func (e *selectionTestLink) Unwrap() error {
	return e.next
}

func (e *selectionTestLink) StackFrames() []StackFrame {
	return e.frames
}

type selectionTestMulti struct {
	children []error
	frames   []StackFrame
}

func (*selectionTestMulti) Error() string {
	return "stack selection multi-error"
}

func (e *selectionTestMulti) Unwrap() []error {
	return e.children
}

func (e *selectionTestMulti) StackFrames() []StackFrame {
	return e.frames
}

type selectionTestUnvisited struct{}

func (selectionTestUnvisited) Error() string {
	return "independent branch"
}

func (selectionTestUnvisited) StackFrames() []StackFrame {
	panic("independent branch must not be inspected")
}

type selectionTestBoundary struct{}

func (selectionTestBoundary) Error() string {
	return "multi-error boundary"
}

func (selectionTestBoundary) Unwrap() []error {
	panic("multi-error boundary must not be unwrapped")
}

func selectionTestFrames(name string) []StackFrame {
	return []StackFrame{
		{
			Function: name,
			File:     name + ".go",
			Line:     42,
		},
	}
}

func requireNoSelectedStack(t *testing.T, root error) {
	t.Helper()

	if hasStack(root) {
		t.Fatal("unexpected stack presence")
	}

	got := selectStack(root)

	if got.present || len(got.frames) != 0 {
		t.Fatalf("unexpected selected stack: %+v", got)
	}
}

func TestStackSelection_Absent(t *testing.T) {
	requireNoSelectedStack(t, nil)
	requireNoSelectedStack(t, errors.New("plain"))
	requireNoSelectedStack(t, &fakeProvider{})
}

func TestStackSelection_DeepestNormalizedStack(t *testing.T) {
	outer := selectionTestFrames("outer")
	middle := selectionTestFrames("middle")
	inner := selectionTestFrames("inner")

	root := &selectionTestLink{
		frames: outer,
		next: &selectionTestLink{
			frames: middle,
			next: &fakeProvider{
				frames: inner,
			},
		},
	}

	if !hasStack(root) {
		t.Fatal("expected stack presence")
	}

	requireInspectedFrames(
		t,
		selectStack(root),
		inner,
	)
}

func TestStackSelection_EmptyProviderDoesNotReplaceStack(t *testing.T) {
	frames := selectionTestFrames("outer")

	root := &selectionTestLink{
		frames: frames,
		next:   &fakeProvider{},
	}

	requireInspectedFrames(
		t,
		selectStack(root),
		frames,
	)
}

func TestStackSelection_UnsupportedDoesNotReplaceStack(t *testing.T) {
	frames := selectionTestFrames("usable")

	root := &selectionTestLink{
		frames: frames,
		next: &inspectionTestTracer{
			value: []string{"unsupported frame"},
		},
	}

	requireInspectedFrames(
		t,
		selectStack(root),
		frames,
	)
}

func TestStackSelection_UnsupportedPresence(t *testing.T) {
	root := &inspectionTestTracer{
		value: []string{"unsupported frame"},
	}

	if !hasStack(root) {
		t.Fatal("external stack presence was lost")
	}

	got := selectStack(root)

	if !got.present || len(got.frames) != 0 {
		t.Fatalf("unexpected selection: %+v", got)
	}

	for _, enriched := range []error{
		Wrap(root, "wrapped"),
		With(root, "component", "test"),
	} {
		structured := requireExactError(t, enriched)

		if len(structured.StackFrames()) != 0 {
			t.Fatal("redundant stack capture")
		}

		selected := selectStack(enriched)

		if !selected.present || len(selected.frames) != 0 {
			t.Fatalf("unsupported presence lost: %+v", selected)
		}
	}
}

func TestStackSelection_ExternalLinearEnrichment(t *testing.T) {
	frames := selectionTestFrames("external")

	original := &fakeProvider{
		frames: frames,
	}

	wrapped := Wrap(original, "wrapped")
	enriched := With(wrapped, "component", "test")
	outer := Wrap(enriched, "outer")

	for _, root := range []error{
		wrapped,
		enriched,
		outer,
	} {
		structured := requireExactError(t, root)

		if len(structured.StackFrames()) != 0 {
			t.Fatal("redundant stack capture")
		}

		requireInspectedFrames(
			t,
			selectStack(root),
			frames,
		)
	}
}

func TestStackSelection_IndependentBranches(t *testing.T) {
	for _, tt := range []struct {
		name string
		join func(...error) error
	}{
		{name: "native", join: errors.Join},
		{name: "errx", join: Join},
	} {
		t.Run(tt.name, func(t *testing.T) {
			leftFrames := selectionTestFrames("left")
			rightFrames := selectionTestFrames("right")

			left := &fakeProvider{frames: leftFrames}
			right := &fakeProvider{frames: rightFrames}

			joined := tt.join(left, right)

			requireNoSelectedStack(t, joined)

			requireInspectedFrames(
				t,
				selectStack(left),
				leftFrames,
			)

			requireInspectedFrames(
				t,
				selectStack(right),
				rightFrames,
			)
		})
	}
}

func TestStackSelection_SharedContextCapture(t *testing.T) {
	left := New("left")
	right := New("right")

	leftFrames := selectStack(left).frames
	rightFrames := selectStack(right).frames

	joined := errors.Join(left, right)

	for _, root := range []error{
		Wrap(joined, "batch failed"),
		With(joined, "operation", "cleanup"),
	} {
		structured := requireExactError(t, root)
		sharedFrames := structured.StackFrames()

		if len(sharedFrames) == 0 {
			t.Fatal("expected shared context stack")
		}

		requireInspectedFrames(
			t,
			selectStack(root),
			sharedFrames,
		)

		enriched := With(root, "runtime.id", 42)
		enrichedError := requireExactError(t, enriched)

		if len(enrichedError.StackFrames()) != 0 {
			t.Fatal("redundant shared context capture")
		}

		requireInspectedFrames(
			t,
			selectStack(enriched),
			sharedFrames,
		)
	}

	requireInspectedFrames(t, selectStack(left), leftFrames)
	requireInspectedFrames(t, selectStack(right), rightFrames)
}

func TestStackSelection_MultiErrorOwnStack(t *testing.T) {
	frames := selectionTestFrames("aggregate")

	root := &selectionTestMulti{
		frames: frames,
		children: []error{
			New("left"),
			New("right"),
		},
	}

	if !hasStack(root) {
		t.Fatal("aggregate stack was not detected")
	}

	requireInspectedFrames(
		t,
		selectStack(root),
		frames,
	)

	enriched := Wrap(root, "batch failed")
	structured := requireExactError(t, enriched)

	if len(structured.StackFrames()) != 0 {
		t.Fatal("redundant aggregate stack capture")
	}

	requireInspectedFrames(
		t,
		selectStack(enriched),
		frames,
	)
}

func TestStackSelection_SingleChildMultiError(t *testing.T) {
	child := New("child")

	requireNoSelectedStack(t, errors.Join(child))
	requireNoSelectedStack(t, Join(child))
}

func TestStackSelection_IndependentBranchesNotVisited(t *testing.T) {
	root := errors.Join(
		selectionTestUnvisited{},
		selectionTestUnvisited{},
	)

	requireNoSelectedStack(t, root)
}

func TestStackSelection_MultiBoundaryNotUnwrapped(t *testing.T) {
	requireNoSelectedStack(t, selectionTestBoundary{})
}

func TestStackSelection_CycleWithoutStack(t *testing.T) {
	first := &selectionTestLink{}
	second := &selectionTestLink{}

	first.next = second
	second.next = first

	requireNoSelectedStack(t, first)
}

func TestStackSelection_CycleWithStack(t *testing.T) {
	frames := selectionTestFrames("cyclic")

	first := &selectionTestLink{}
	second := &selectionTestLink{
		frames: frames,
	}

	first.next = second
	second.next = first

	if !hasStack(first) {
		t.Fatal("expected stack in cyclic chain")
	}

	requireInspectedFrames(
		t,
		selectStack(first),
		frames,
	)
}

func TestStackSelection_DepthLimit(t *testing.T) {
	var root error = &fakeProvider{
		frames: selectionTestFrames("beyond-limit"),
	}

	for range maxTraversalDepth {
		root = &selectionTestLink{
			next: root,
		}
	}

	requireNoSelectedStack(t, root)
}

func TestStackSelection_ExactDepthLimit(t *testing.T) {
	frames := selectionTestFrames("last-visible")

	var root error = &fakeProvider{
		frames: frames,
	}

	for range maxTraversalDepth - 1 {
		root = &selectionTestLink{
			next: root,
		}
	}

	if !hasStack(root) {
		t.Fatal("stack within depth budget was missed")
	}

	requireInspectedFrames(
		t,
		selectStack(root),
		frames,
	)
}

func TestStackSelection_ExternalLogValue(t *testing.T) {
	pcs := inspectionTestCapturePCs()

	original := &fakeStackErr{
		frames: pcs,
	}

	expected := inspectStack(original)

	requireResolvedPCs(t, expected)

	root := Wrap(original, "external failure")
	structured := requireExactError(t, root)

	if len(structured.StackFrames()) != 0 {
		t.Fatal("unexpected native stack capture")
	}

	value := structured.LogValue()

	count := 0

	for _, a := range value.Group() {
		if a.Key != "stack_trace" {
			continue
		}

		count++

		want := stackAttrs(expected.frames)

		if !reflect.DeepEqual(a.Value.Any(), want) {
			t.Fatalf(
				"stack_trace = %+v, want %+v",
				a.Value.Any(),
				want,
			)
		}
	}

	if count != 1 {
		t.Fatalf("got %d stack_trace attributes, want 1", count)
	}
}

func TestStackSelection_NativeWrapper(t *testing.T) {
	frames := selectionTestFrames("external")

	root := fmt.Errorf(
		"native wrapper: %w",
		&fakeProvider{frames: frames},
	)

	if !hasStack(root) {
		t.Fatal("external stack behind native wrapper missed")
	}

	requireInspectedFrames(
		t,
		selectStack(root),
		frames,
	)
}

func TestStackSelection_Concurrent(t *testing.T) {
	frames := selectionTestFrames("shared")

	root := &selectionTestLink{
		next: &fakeProvider{
			frames: frames,
		},
	}

	var wg sync.WaitGroup

	for range 16 {
		wg.Go(func() {
			for range 32 {
				if !hasStack(root) {
					t.Error("stack presence lost")
					return
				}

				got := selectStack(root)

				if !got.present ||
					!reflect.DeepEqual(got.frames, frames) {
					t.Errorf("unexpected selection: %+v", got)
					return
				}

				got.frames[0] = StackFrame{}
			}
		})
	}

	wg.Wait()

	requireInspectedFrames(
		t,
		selectStack(root),
		selectionTestFrames("shared"),
	)
}
