package errx

import (
	"errors"
	"log/slog"
	"reflect"
	"testing"
)

func selectTestRenderContext(root error) renderContext {
	snapshot := buildRenderSnapshot(root)
	evaluation := evaluateRenderSnapshot(snapshot)

	return selectRenderContext(
		snapshot,
		evaluation,
		0,
	)
}

func TestRenderContext_Nil(t *testing.T) {
	got := selectTestRenderContext(nil)

	if len(got.attrs) != 0 ||
		got.stack.present ||
		len(got.stack.frames) != 0 {
		t.Fatal("nil error produced diagnostic context")
	}
}

func TestRenderContext_AttributePrecedence(t *testing.T) {
	root := Wrap(
		Wrap(
			New(
				"original",
				"component", "database",
				"origin", "query",
			),
			"middle",
			"component", "service",
			"layer", "business",
		),
		"outer",
		"component", "handler",
		"request_id", "r-42",
	)

	got := selectTestRenderContext(root)

	assertAttrs(
		t,
		got.attrs,
		[]slog.Attr{
			slog.String("component", "handler"),
			slog.String("request_id", "r-42"),
			slog.String("layer", "business"),
			slog.String("origin", "query"),
		},
	)
}

func TestRenderContext_ExistingAttributeContract(t *testing.T) {
	root := With(
		New(
			"original",
			slog.Group(
				"",
				slog.String("component", "database"),
				slog.String("operation", "query"),
			),
			slog.Group(
				"metadata",
				slog.String("source", "inner"),
			),
		),
		slog.String("component", "handler"),
		slog.Group(
			"metadata",
			slog.String("source", "outer"),
		),
	)

	got := selectTestRenderContext(root)

	assertAttrs(t, got.attrs, Attrs(root))
}

func TestRenderContext_DeepestStack(t *testing.T) {
	inner := &Error{
		err:    errors.New("inner"),
		origin: originNew,
		stack: []StackFrame{
			{
				Function: "origin",
				File:     "origin.go",
				Line:     42,
			},
		},
	}

	outer := &Error{
		err:    inner,
		origin: originWith,
		stack: []StackFrame{
			{
				Function: "outer",
				File:     "outer.go",
				Line:     10,
			},
		},
	}

	got := selectTestRenderContext(outer)

	requireInspectedFrames(
		t,
		got.stack,
		inner.stack,
	)
}

func TestRenderContext_UnsupportedStack(t *testing.T) {
	root := &inspectionTestTracer{
		value: []string{"unsupported stack"},
	}

	got := selectTestRenderContext(root)

	if !got.stack.present ||
		len(got.stack.frames) != 0 {
		t.Fatal("unsupported stack presence was lost")
	}
}

func TestRenderContext_UnsupportedDoesNotReplaceFrames(t *testing.T) {
	frames := []StackFrame{
		{
			Function: "outer",
			File:     "outer.go",
			Line:     42,
		},
	}

	root := &Error{
		err: &inspectionTestTracer{
			value: []string{"unsupported"},
		},
		origin: originWith,
		stack:  frames,
	}

	got := selectTestRenderContext(root)

	requireInspectedFrames(t, got.stack, frames)
}

func TestRenderContext_BranchIsolation(t *testing.T) {
	root := Wrap(
		Join(
			New(
				"database failure",
				"component", "database",
			),
			New(
				"network failure",
				"component", "network",
			),
		),
		"batch failed",
		"batch_id", "b-42",
	)

	snapshot := buildRenderSnapshot(root)
	evaluation := evaluateRenderSnapshot(snapshot)

	shared := selectRenderContext(
		snapshot,
		evaluation,
		0,
	)

	assertAttrs(
		t,
		shared.attrs,
		[]slog.Attr{
			slog.String("batch_id", "b-42"),
		},
	)

	requireInspectedFrames(
		t,
		shared.stack,
		requireExactError(t, root).stack,
	)

	boundary := snapshot.diagnosticCause(0)
	children := snapshot.nodes[boundary].children

	if len(children) != 2 {
		t.Fatal("expected two independent branches")
	}

	for i, component := range []string{
		"database",
		"network",
	} {
		context := selectRenderContext(
			snapshot,
			evaluation,
			children[i],
		)

		assertAttrs(
			t,
			context.attrs,
			[]slog.Attr{
				slog.String("component", component),
			},
		)

		if !context.stack.present ||
			len(context.stack.frames) == 0 {
			t.Fatal("independent branch stack was lost")
		}
	}
}

func TestRenderContext_NoProviderReevaluation(t *testing.T) {
	provider := &evaluationTestProvider{
		message: "external",
		attrs: []slog.Attr{
			slog.String("component", "database"),
		},
		frames: []StackFrame{
			{
				Function: "query",
				File:     "query.go",
				Line:     42,
			},
		},
	}

	snapshot := buildRenderSnapshot(provider)
	evaluation := evaluateRenderSnapshot(snapshot)

	first := selectRenderContext(
		snapshot,
		evaluation,
		0,
	)

	second := selectRenderContext(
		snapshot,
		evaluation,
		0,
	)

	if !reflect.DeepEqual(first, second) {
		t.Fatal("context selection is inconsistent")
	}

	if provider.messageCalls != 1 ||
		provider.attrCalls != 1 ||
		provider.stackCalls != 1 {
		t.Fatal("context selection reevaluated provider")
	}
}

func TestRenderContext_ReservedKeys(t *testing.T) {
	root := New(
		"actual failure",
		"message", "fake message",
		"cause", "fake cause",
		"stack_trace", "fake trace",
		"stack_status", "fake status",
		"_errx", "fake diagnostics",
		"component", "database",
		slog.Group(
			"",
			slog.String("cause", "inline fake cause"),
			slog.String("operation", "query"),
		),
		slog.Group(
			"metadata",
			slog.String("message", "user message"),
			slog.String("cause", "user cause"),
			slog.String("_errx", "user metadata"),
		),
	)

	context := selectTestRenderContext(root)
	filtered := appendRenderUserAttrs(nil, context.attrs)

	assertAttrs(
		t,
		filtered,
		[]slog.Attr{
			slog.String("component", "database"),
			slog.String("operation", "query"),
			slog.Group(
				"metadata",
				slog.String("message", "user message"),
				slog.String("cause", "user cause"),
				slog.String("_errx", "user metadata"),
			),
		},
	)

	if len(Attrs(root)) != len(context.attrs) {
		t.Fatal("rendering changed original attributes")
	}
}

func TestRenderContext_ReservedKeyFilteringOwnership(t *testing.T) {
	original := []slog.Attr{
		slog.String("message", "reserved"),
		slog.String("component", "original"),
	}

	filtered := appendRenderUserAttrs(nil, original)

	if len(filtered) != 1 {
		t.Fatal("unexpected filtered attribute count")
	}

	filtered[0] = slog.String("component", "changed")

	if original[1].Value.String() != "original" {
		t.Fatal("filtering modified original attributes")
	}
}

func TestAppendRenderUserAttrs_PreservesDestination(t *testing.T) {
	dst := make([]slog.Attr, 0, 4)
	dst = append(dst, slog.String("message", "failure"))

	source := []slog.Attr{
		slog.String("message", "reserved"),
		slog.String("component", "worker"),
		slog.String("cause", "reserved"),
		slog.Int("attempt", 2),
	}

	got := appendRenderUserAttrs(dst, source)

	want := []slog.Attr{
		slog.String("message", "failure"),
		slog.String("component", "worker"),
		slog.Int("attempt", 2),
	}

	assertAttrs(t, got, want)

	got[1] = slog.String("component", "modified")

	if !source[1].Equal(slog.String("component", "worker")) {
		t.Fatal("appending attributes modified the source slice")
	}
}

func TestAppendRenderUserAttrs_AllReserved(t *testing.T) {
	source := []slog.Attr{
		slog.String("message", "reserved"),
		slog.String("cause", "reserved"),
		slog.String("stack_trace", "reserved"),
		slog.String("stack_status", "reserved"),
		slog.String("_errx", "reserved"),
	}

	if got := appendRenderUserAttrs(nil, source); got != nil {
		t.Fatalf("expected nil attributes, got %v", got)
	}

	dst := []slog.Attr{
		slog.String("message", "failure"),
	}

	got := appendRenderUserAttrs(dst, source)

	assertAttrs(t, got, dst)
}

func TestAppendRenderUserAttrs_EmptySource(t *testing.T) {
	if got := appendRenderUserAttrs(nil, nil); got != nil {
		t.Fatalf("expected nil attributes, got %v", got)
	}

	dst := []slog.Attr{
		slog.String("message", "failure"),
	}

	got := appendRenderUserAttrs(dst, nil)

	assertAttrs(t, got, dst)
}
