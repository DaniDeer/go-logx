package errx

import (
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

type evaluationTestProvider struct {
	message string
	attrs   []slog.Attr
	frames  []StackFrame

	messageCalls int
	attrCalls    int
	stackCalls   int
}

func (e *evaluationTestProvider) Error() string {
	e.messageCalls++
	return e.message
}

func (e *evaluationTestProvider) Attrs() []slog.Attr {
	e.attrCalls++
	return e.attrs
}

func (e *evaluationTestProvider) StackFrames() []StackFrame {
	e.stackCalls++
	return e.frames
}

type evaluationTestUnvisited struct{}

func (evaluationTestUnvisited) Error() string {
	panic("uncaptured error must not be evaluated")
}

type evaluationTestAggregate struct {
	children []error
}

func (*evaluationTestAggregate) Error() string {
	panic("aggregate Error must not be called")
}

func (e *evaluationTestAggregate) Unwrap() []error {
	return e.children
}

func evaluateTestError(err error) renderEvaluation {
	return evaluateRenderSnapshot(
		buildRenderSnapshot(err),
	)
}

func TestRenderEvaluation_Nil(t *testing.T) {
	got := evaluateTestError(nil)

	if len(got.nodes) != 0 ||
		got.messageLimited ||
		got.attrLimited {
		t.Fatalf("unexpected nil evaluation: %+v", got)
	}
}

func TestRenderEvaluation_ConstructorMessages(t *testing.T) {
	for _, root := range []error{
		New("failure"),
		Wrap(errors.New("original"), "wrapped"),
		With(errors.New("original")),
		With(Wrap(New("original"), "wrapped")),
		Join(New("first"), New("second")),
		With(errors.Join(
			errors.New("first"),
			errors.New("second"),
		)),
	} {
		got := evaluateTestError(root)

		if got.nodes[0].message != root.Error() {
			t.Fatalf(
				"message = %q, want %q",
				got.nodes[0].message,
				root.Error(),
			)
		}

		if got.messageLimited {
			t.Fatal("ordinary message was truncated")
		}
	}
}

func TestRenderEvaluation_NodeLocalProviders(t *testing.T) {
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

	got := evaluateTestError(provider)

	node := got.nodes[0]

	if node.message != provider.message {
		t.Fatal("message was lost")
	}

	if !reflect.DeepEqual(node.attrs, provider.attrs) {
		t.Fatal("attributes were lost")
	}

	requireInspectedFrames(
		t,
		node.stack,
		provider.frames,
	)

	if provider.messageCalls != 1 ||
		provider.attrCalls != 1 ||
		provider.stackCalls != 1 {
		t.Fatalf(
			"unexpected provider calls: %+v",
			provider,
		)
	}
}

func TestRenderEvaluation_IndependentOwnership(t *testing.T) {
	provider := &evaluationTestProvider{
		message: "external",
		attrs: []slog.Attr{
			slog.String("key", "original"),
		},
		frames: []StackFrame{
			{
				Function: "original",
				File:     "original.go",
				Line:     1,
			},
		},
	}

	got := evaluateTestError(provider)

	got.nodes[0].attrs[0] = slog.String("key", "changed")
	got.nodes[0].stack.frames[0] = StackFrame{}

	if provider.attrs[0].Value.String() != "original" {
		t.Fatal("provider attributes were modified")
	}

	if provider.frames[0].Function != "original" {
		t.Fatal("provider stack was modified")
	}
}

func TestRenderEvaluation_MessageBudget(t *testing.T) {
	message := strings.Repeat("x", maxRenderMessageBytes+100)

	got := evaluateTestError(New(message))

	if len(got.nodes[0].message) != maxRenderMessageBytes {
		t.Fatal("message budget was not enforced")
	}

	if !got.messageLimited {
		t.Fatal("message truncation was not recorded")
	}
}

func TestRenderEvaluation_UTF8Boundary(t *testing.T) {
	message := strings.Repeat(
		"x",
		maxRenderMessageBytes-1,
	) + "€"

	got := evaluateTestError(errors.New(message))

	if len(got.nodes[0].message) >= maxRenderMessageBytes {
		t.Fatal("UTF-8 truncation boundary was not respected")
	}

	if !utf8.ValidString(got.nodes[0].message) {
		t.Fatal("truncation produced invalid UTF-8")
	}

	if !got.messageLimited {
		t.Fatal("message truncation was not recorded")
	}
}

func TestRenderEvaluation_ExactMessageBudget(t *testing.T) {
	message := strings.Repeat("x", maxRenderMessageBytes)

	got := evaluateTestError(errors.New(message))

	if got.nodes[0].message != message ||
		got.messageLimited {
		t.Fatal("exact message budget incorrectly truncated")
	}
}

func TestRenderEvaluation_AggregateMessageBudget(t *testing.T) {
	message := strings.Repeat("x", maxRenderMessageBytes/2)

	root := Join(
		errors.New(message),
		errors.New(message),
		errors.New(message),
	)

	got := evaluateTestError(root)

	if len(got.nodes[0].message) != maxRenderMessageBytes {
		t.Fatal("aggregate exceeded its message budget")
	}

	if !got.messageLimited {
		t.Fatal("aggregate truncation was not recorded")
	}
}

func TestRenderEvaluation_UncapturedBranchesNotEvaluated(t *testing.T) {
	children := make([]error, maxTraversalNodes+10)

	for i := range maxTraversalNodes - 1 {
		children[i] = errors.New("visible")
	}

	for i := maxTraversalNodes - 1; i < len(children); i++ {
		children[i] = evaluationTestUnvisited{}
	}

	snapshot := buildRenderSnapshot(Join(children...))

	if !snapshot.incomplete() {
		t.Fatal("expected incomplete snapshot")
	}

	got := evaluateRenderSnapshot(snapshot)

	if len(got.nodes) != maxTraversalNodes {
		t.Fatal("evaluation escaped snapshot bounds")
	}
}

func TestRenderEvaluation_ExternalAggregate(t *testing.T) {
	root := &evaluationTestAggregate{
		children: []error{
			errors.New("first"),
			errors.New("second"),
		},
	}

	got := evaluateTestError(root)

	if got.nodes[0].message != "first\nsecond" {
		t.Fatalf(
			"unexpected aggregate message: %q",
			got.nodes[0].message,
		)
	}
}

func TestRenderEvaluation_LocalAttributeBudget(t *testing.T) {
	attrs := make([]slog.Attr, maxRenderNodeAttrs+10)

	for i := range attrs {
		attrs[i] = slog.Int("field", i)
	}

	root := &evaluationTestProvider{
		message: "failure",
		attrs:   attrs,
	}

	got := evaluateTestError(root)

	if len(got.nodes[0].attrs) != maxRenderNodeAttrs {
		t.Fatal("local attribute budget was not enforced")
	}

	if !got.attrLimited {
		t.Fatal("attribute truncation was not recorded")
	}
}

func TestRenderEvaluation_GlobalAttributeBudget(t *testing.T) {
	count := maxRenderTotalAttrs/maxRenderNodeAttrs + 2
	children := make([]error, count)

	for i := range children {
		attrs := make([]slog.Attr, maxRenderNodeAttrs)

		for j := range attrs {
			attrs[j] = slog.Int("field", j)
		}

		children[i] = &evaluationTestProvider{
			message: "failure",
			attrs:   attrs,
		}
	}

	got := evaluateTestError(Join(children...))

	total := 0

	for _, node := range got.nodes {
		total += len(node.attrs)
	}

	if total != maxRenderTotalAttrs {
		t.Fatalf("attribute count = %d", total)
	}

	if !got.attrLimited {
		t.Fatal("global attribute truncation was not recorded")
	}

	if len(got.nodes[1].attrs) != maxRenderNodeAttrs {
		t.Fatal("earlier node lost attribute precedence")
	}

	if len(got.nodes[len(got.nodes)-1].attrs) != 0 {
		t.Fatal("exhausted global attribute budget was reused")
	}
}

func TestRenderEvaluation_OwnStructuredCycle(t *testing.T) {
	root := &Error{
		origin: originWith,
	}

	root.err = root

	snapshot := buildRenderSnapshot(root)

	if !snapshot.incomplete() {
		t.Fatal("expected cycle detection")
	}

	got := evaluateRenderSnapshot(snapshot)

	if got.nodes[0].message != renderUnavailableMessage {
		t.Fatal("cyclic message was not safely represented")
	}
}

func TestRenderEvaluation_UnsupportedStack(t *testing.T) {
	root := &inspectionTestTracer{
		value: []string{"external stack"},
	}

	got := evaluateTestError(root)

	stack := got.nodes[0].stack

	if !stack.present || len(stack.frames) != 0 {
		t.Fatal("unsupported stack presence was lost")
	}
}
