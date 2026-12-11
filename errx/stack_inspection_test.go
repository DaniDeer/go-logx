package errx

import (
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
)

type inspectionTestTracer struct {
	value any
}

func (*inspectionTestTracer) Error() string {
	return "external stack"
}

func (e *inspectionTestTracer) StackTrace() any {
	return e.value
}

// Named types simulate the representation used by external
// stack libraries without introducing a module dependency.
type inspectionTestPC uintptr

type inspectionTestTrace []inspectionTestPC

type inspectionTestConcreteTracer struct {
	trace inspectionTestTrace
}

func (*inspectionTestConcreteTracer) Error() string {
	return "concrete external stack"
}

func (e *inspectionTestConcreteTracer) StackTrace() inspectionTestTrace {
	return e.trace
}

type inspectionTestFrameTracer struct {
	frames []StackFrame
}

func (*inspectionTestFrameTracer) Error() string {
	return "normalized external stack"
}

func (e *inspectionTestFrameTracer) StackTrace() []StackFrame {
	return e.frames
}

type inspectionTestDualProvider struct {
	frames []StackFrame
	trace  any
}

func (*inspectionTestDualProvider) Error() string {
	return "dual stack provider"
}

func (e *inspectionTestDualProvider) StackFrames() []StackFrame {
	return e.frames
}

func (e *inspectionTestDualProvider) StackTrace() any {
	return e.trace
}

type inspectionTestInvalidSignature struct{}

func (inspectionTestInvalidSignature) Error() string {
	return "invalid stack signature"
}

func (inspectionTestInvalidSignature) StackTrace(
	_ int,
) []StackFrame {
	panic("invalid method must not be called")
}

type inspectionTestVariadicSignature struct{}

func (inspectionTestVariadicSignature) Error() string {
	return "variadic stack signature"
}

func (inspectionTestVariadicSignature) StackTrace(
	_ ...int,
) []StackFrame {
	panic("variadic method must not be called")
}

type inspectionTestMultipleReturns struct{}

func (inspectionTestMultipleReturns) Error() string {
	return "multiple stack return values"
}

func (inspectionTestMultipleReturns) StackTrace() (
	[]StackFrame,
	error,
) {
	panic("invalid method must not be called")
}

type inspectionTestUnwrapBoundary struct{}

func (inspectionTestUnwrapBoundary) Error() string {
	return "unwrap boundary"
}

func (inspectionTestUnwrapBoundary) Unwrap() error {
	panic("node-local inspection must not unwrap")
}

func inspectionTestFrames() []StackFrame {
	return []StackFrame{
		{
			Function: "example.query",
			File:     "query.go",
			Line:     42,
		},
		{
			Function: "example.fetch",
			File:     "fetch.go",
			Line:     17,
		},
	}
}

//go:noinline
func inspectionTestCapturePCs() []uintptr {
	pcs := make([]uintptr, maxStackFrames)
	n := runtime.Callers(1, pcs)

	return pcs[:n]
}

func requireInspectedFrames(
	t *testing.T,
	got stackInspection,
	want []StackFrame,
) {
	t.Helper()

	if !got.present {
		t.Fatal("expected stack presence")
	}

	if !reflect.DeepEqual(got.frames, want) {
		t.Fatalf("frames = %+v, want %+v", got.frames, want)
	}
}

func requireResolvedPCs(
	t *testing.T,
	got stackInspection,
) {
	t.Helper()

	if !got.present {
		t.Fatal("expected stack presence")
	}

	if len(got.frames) == 0 {
		t.Fatal("expected normalized frames")
	}

	if len(got.frames) > maxStackFrames {
		t.Fatalf("frame limit exceeded: %d", len(got.frames))
	}

	foundCapture := false

	for _, frame := range got.frames {
		if frame.Function == "" ||
			frame.File == "" ||
			frame.Line <= 0 {
			t.Fatalf("invalid normalized frame: %+v", frame)
		}

		if strings.HasSuffix(
			frame.Function,
			".inspectionTestCapturePCs",
		) {
			foundCapture = true
		}
	}

	if !foundCapture {
		t.Fatal("capture origin missing from normalized stack")
	}
}

func TestStackInspection_Absent(t *testing.T) {
	var nilTracer *inspectionTestTracer
	var nilProvider *fakeProvider
	var nilConcrete *inspectionTestConcreteTracer

	for _, tt := range []struct {
		name string
		err  error
	}{
		{name: "nil"},
		{name: "plain", err: errors.New("plain")},
		{name: "typed nil tracer", err: nilTracer},
		{name: "typed nil provider", err: nilProvider},
		{name: "typed nil concrete", err: nilConcrete},
		{name: "empty provider", err: &fakeProvider{}},
		{
			name: "nil explicit stack",
			err:  &inspectionTestTracer{},
		},
		{
			name: "typed nil slice",
			err: &inspectionTestTracer{
				value: []uintptr(nil),
			},
		},
		{
			name: "empty slice",
			err: &inspectionTestTracer{
				value: []uintptr{},
			},
		},
		{
			name: "empty array",
			err: &inspectionTestTracer{
				value: [0]uintptr{},
			},
		},
		{
			name: "typed nil pointer",
			err: &inspectionTestTracer{
				value: (*StackFrame)(nil),
			},
		},
		{
			name: "empty concrete stack",
			err:  &inspectionTestConcreteTracer{},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := inspectStack(tt.err)

			if got.present || len(got.frames) != 0 {
				t.Fatalf("unexpected stack: %+v", got)
			}
		})
	}
}

func TestStackInspection_Native(t *testing.T) {
	root := New("native failure")
	structured := requireExactError(t, root)
	want := structured.StackFrames()

	if len(want) == 0 {
		t.Fatal("expected native stack")
	}

	requireInspectedFrames(
		t,
		inspectStack(root),
		want,
	)
}

func TestStackInspection_NormalizedProviders(t *testing.T) {
	frames := inspectionTestFrames()

	type namedFrames []StackFrame

	for _, tt := range []struct {
		name string
		err  error
	}{
		{
			name: "StackFrames",
			err:  &fakeProvider{frames: frames},
		},
		{
			name: "explicit StackTrace",
			err: &inspectionTestTracer{
				value: frames,
			},
		},
		{
			name: "concrete StackTrace",
			err: &inspectionTestFrameTracer{
				frames: frames,
			},
		},
		{
			name: "named frame slice",
			err: &inspectionTestTracer{
				value: namedFrames(frames),
			},
		},
		{
			name: "frame array",
			err: &inspectionTestTracer{
				value: [2]StackFrame{
					frames[0],
					frames[1],
				},
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			requireInspectedFrames(
				t,
				inspectStack(tt.err),
				frames,
			)
		})
	}
}

func TestStackInspection_ValidProgramCounters(t *testing.T) {
	pcs := inspectionTestCapturePCs()

	requireResolvedPCs(t, inspectStack(
		&inspectionTestTracer{value: pcs},
	))

	requireResolvedPCs(t, inspectStack(
		&fakeStackErr{frames: pcs},
	))
}

func TestStackInspection_NamedProgramCounters(t *testing.T) {
	pcs := inspectionTestCapturePCs()

	trace := make(inspectionTestTrace, len(pcs))

	for i, pc := range pcs {
		trace[i] = inspectionTestPC(pc)
	}

	requireResolvedPCs(t, inspectStack(
		&inspectionTestConcreteTracer{
			trace: trace,
		},
	))
}

func TestStackInspection_InvalidProgramCounters(t *testing.T) {
	for _, pcs := range [][]uintptr{
		{0},
		{1, 2, 3},
		{0, 1, 2, 3},
	} {
		got := inspectStack(
			&fakeStackErr{frames: pcs},
		)

		if !got.present {
			t.Fatal("external stack presence was lost")
		}

		if len(got.frames) != 0 {
			t.Fatalf("fabricated frames: %+v", got.frames)
		}
	}
}

func TestStackInspection_MixedProgramCounters(t *testing.T) {
	pcs := append(
		[]uintptr{0, 1, 2},
		inspectionTestCapturePCs()...,
	)

	requireResolvedPCs(t, inspectStack(
		&fakeStackErr{frames: pcs},
	))
}

func TestStackInspection_UnsupportedRepresentations(t *testing.T) {
	for _, value := range []any{
		[]string{"external frame"},
		"external stack",
		struct{ Trace string }{
			Trace: "external",
		},
	} {
		got := inspectStack(
			&inspectionTestTracer{value: value},
		)

		if !got.present {
			t.Fatalf("stack presence lost for %T", value)
		}

		if len(got.frames) != 0 {
			t.Fatalf("unexpected normalization for %T", value)
		}
	}
}

func TestStackInspection_InvalidSignatures(t *testing.T) {
	for _, root := range []error{
		inspectionTestInvalidSignature{},
		inspectionTestVariadicSignature{},
		inspectionTestMultipleReturns{},
	} {
		got := inspectStack(root)

		if got.present || len(got.frames) != 0 {
			t.Fatalf("unexpected stack: %+v", got)
		}
	}
}

func TestStackInspection_NodeLocal(t *testing.T) {
	inner := &fakeProvider{
		frames: inspectionTestFrames(),
	}

	root := fmt.Errorf("wrapped: %w", inner)

	for _, err := range []error{
		root,
		errors.Join(inner),
		inspectionTestUnwrapBoundary{},
	} {
		got := inspectStack(err)

		if got.present || len(got.frames) != 0 {
			t.Fatalf("inspection crossed node boundary: %+v", got)
		}
	}
}

func TestStackInspection_ProviderPrecedence(t *testing.T) {
	frames := inspectionTestFrames()

	alternative := []StackFrame{
		{
			Function: "alternative",
			File:     "alternative.go",
			Line:     1,
		},
	}

	root := &inspectionTestDualProvider{
		frames: frames,
		trace:  alternative,
	}

	requireInspectedFrames(
		t,
		inspectStack(root),
		frames,
	)

	root.frames = nil

	requireInspectedFrames(
		t,
		inspectStack(root),
		alternative,
	)
}

func TestStackInspection_DefensiveOwnership(t *testing.T) {
	for _, tt := range []struct {
		name string
		make func([]StackFrame) error
	}{
		{
			name: "provider",
			make: func(frames []StackFrame) error {
				return &fakeProvider{frames: frames}
			},
		},
		{
			name: "explicit tracer",
			make: func(frames []StackFrame) error {
				return &inspectionTestTracer{value: frames}
			},
		},
		{
			name: "concrete tracer",
			make: func(frames []StackFrame) error {
				return &inspectionTestFrameTracer{
					frames: frames,
				}
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			source := inspectionTestFrames()
			root := tt.make(source)

			got := inspectStack(root)

			requireInspectedFrames(t, got, source)

			got.frames[0] = StackFrame{}

			if !reflect.DeepEqual(
				source,
				inspectionTestFrames(),
			) {
				t.Fatal("provider frames were modified")
			}

			requireInspectedFrames(
				t,
				inspectStack(root),
				inspectionTestFrames(),
			)
		})
	}
}

func TestStackInspection_FrameBudget(t *testing.T) {
	frames := make([]StackFrame, maxStackFrames*4)

	for i := range frames {
		frames[i] = StackFrame{
			Function: "example",
			File:     "example.go",
			Line:     i + 1,
		}
	}

	for _, root := range []error{
		&fakeProvider{frames: frames},
		&inspectionTestTracer{value: frames},
		&inspectionTestFrameTracer{frames: frames},
	} {
		requireInspectedFrames(
			t,
			inspectStack(root),
			frames[:maxStackFrames],
		)
	}
}

func TestStackInspection_ProgramCounterBudget(t *testing.T) {
	// Valid PCs beyond the input budget must not be inspected.
	pcs := make([]uintptr, maxStackFrames)

	pcs = append(
		pcs,
		inspectionTestCapturePCs()...,
	)

	got := inspectStack(
		&fakeStackErr{frames: pcs},
	)

	if !got.present || len(got.frames) != 0 {
		t.Fatalf("PC input budget violated: %+v", got)
	}
}

func TestStackInspection_Concurrent(t *testing.T) {
	frames := inspectionTestFrames()

	root := &inspectionTestFrameTracer{
		frames: frames,
	}

	var wg sync.WaitGroup

	for range 16 {
		wg.Go(func() {
			for range 32 {
				got := inspectStack(root)

				if !got.present ||
					!reflect.DeepEqual(got.frames, frames) {
					t.Errorf("unexpected stack: %+v", got)
					return
				}

				got.frames[0] = StackFrame{}
			}
		})
	}

	wg.Wait()

	requireInspectedFrames(
		t,
		inspectStack(root),
		inspectionTestFrames(),
	)
}
