package errx

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"
)

func renderTestJSON(
	t *testing.T,
	err error,
) map[string]any {
	t.Helper()

	var output bytes.Buffer

	logger := slog.New(
		slog.NewJSONHandler(&output, nil),
	)

	logger.Error(
		"operation failed",
		slog.Any("error", err),
	)

	var decoded map[string]any

	if decodeErr := json.Unmarshal(
		output.Bytes(),
		&decoded,
	); decodeErr != nil {
		t.Fatalf(
			"invalid JSON output: %v",
			decodeErr,
		)
	}

	return requireRenderObject(
		t,
		decoded["error"],
	)
}

func requireRenderObject(
	t *testing.T,
	value any,
) map[string]any {
	t.Helper()

	object, ok := value.(map[string]any)

	if !ok {
		t.Fatalf("expected JSON object, got %T", value)
	}

	return object
}

func TestRenderJSON_New(t *testing.T) {
	got := renderTestJSON(
		t,
		New(
			"failure",
			"component", "database",
		),
	)

	if got["message"] != "failure" {
		t.Fatal("unexpected message")
	}

	if got["component"] != "database" {
		t.Fatal("attribute was lost")
	}

	if _, ok := got["stack_trace"]; !ok {
		t.Fatal("stack was lost")
	}

	if _, ok := got["cause"]; ok {
		t.Fatal("unexpected redundant cause")
	}

	if _, ok := got["_errx"]; ok {
		t.Fatal("ordinary error contains truncation diagnostics")
	}
}

func TestRenderJSON_LinearCause(t *testing.T) {
	root := Wrap(
		New(
			"connection refused",
			"component", "database",
		),
		"request failed",
		"request_id", "r-42",
	)

	got := renderTestJSON(t, root)

	if got["message"] != "request failed: connection refused" {
		t.Fatal("outer message was changed")
	}

	if got["component"] != "database" ||
		got["request_id"] != "r-42" {
		t.Fatal("merged context was lost")
	}

	if _, ok := got["stack_trace"]; !ok {
		t.Fatal("outer stack is missing")
	}

	cause := requireRenderObject(t, got["cause"])

	if cause["message"] != "connection refused" {
		t.Fatal("inner message was lost")
	}

	if cause["component"] != "database" {
		t.Fatal("inner context was lost")
	}

	if _, ok := cause["stack_trace"]; ok {
		t.Fatal("linear stack was duplicated")
	}

	if _, ok := cause["request_id"]; ok {
		t.Fatal("outer context leaked into cause")
	}
}

func TestRenderJSON_WithStructuredError(t *testing.T) {
	root := With(
		New(
			"original failure",
			"component", "database",
		),
		"request_id", "r-42",
	)

	got := renderTestJSON(t, root)

	cause := requireRenderObject(t, got["cause"])

	if cause["message"] != "original failure" {
		t.Fatal("With skipped the original structured error")
	}

	if cause["component"] != "database" {
		t.Fatal("original error context was lost")
	}

	if _, ok := cause["stack_trace"]; ok {
		t.Fatal("With duplicated the linear stack")
	}
}

func TestRenderJSON_PlainCause(t *testing.T) {
	root := Wrap(
		errors.New("connection refused"),
		"request failed",
	)

	got := renderTestJSON(t, root)

	if got["cause"] != "connection refused" {
		t.Fatal("plain cause must remain a string")
	}
}

func TestRenderJSON_IndexedMultiError(t *testing.T) {
	root := Join(
		New(
			"database failure",
			"component", "database",
		),
		errors.New("plain failure"),
		New(
			"network failure",
			"component", "network",
		),
	)

	got := renderTestJSON(t, root)

	if len(got) != 3 {
		t.Fatal("unexpected aggregate fields")
	}

	first := requireRenderObject(t, got["0"])
	third := requireRenderObject(t, got["2"])

	if first["component"] != "database" {
		t.Fatal("first branch context was lost")
	}

	if third["component"] != "network" {
		t.Fatal("third branch context was lost")
	}

	if got["1"] != "plain failure" {
		t.Fatal("plain branch representation changed")
	}

	for _, branch := range []map[string]any{
		first,
		third,
	} {
		if _, ok := branch["stack_trace"]; !ok {
			t.Fatal("independent branch stack was lost")
		}
	}
}

func TestRenderJSON_WrappedNativeMultiError(t *testing.T) {
	root := Wrap(
		errors.Join(
			New("database failure", "component", "database"),
			New("network failure", "component", "network"),
		),
		"batch failed",
		"batch_id", "b-42",
	)

	got := renderTestJSON(t, root)

	if got["batch_id"] != "b-42" {
		t.Fatal("shared context is missing")
	}

	if _, ok := got["component"]; ok {
		t.Fatal("branch attribute leaked into shared context")
	}

	if _, ok := got["stack_trace"]; !ok {
		t.Fatal("shared stack is missing")
	}

	cause := requireRenderObject(t, got["cause"])

	for i, key := range []string{"0", "1"} {
		branch := requireRenderObject(t, cause[key])

		want := []string{"database", "network"}[i]

		if branch["component"] != want {
			t.Fatal("branch context was mixed")
		}

		if _, ok := branch["batch_id"]; ok {
			t.Fatal("shared attribute leaked into branch")
		}

		if _, ok := branch["stack_trace"]; !ok {
			t.Fatal("branch stack is missing")
		}
	}
}

func TestRenderJSON_ReservedKeys(t *testing.T) {
	got := renderTestJSON(
		t,
		New(
			"actual failure",
			"message", "fake message",
			"cause", "fake cause",
			"stack_trace", "fake stack",
			"stack_status", "fake status",
			"_errx", "fake diagnostics",
			"component", "database",
		),
	)

	if got["message"] != "actual failure" {
		t.Fatal("reserved message was overridden")
	}

	if got["component"] != "database" {
		t.Fatal("ordinary user attribute was lost")
	}

	if _, ok := got["stack_trace"].([]any); !ok {
		t.Fatal("reserved stack trace was overridden")
	}

	for _, key := range []string{
		"cause",
		"stack_status",
		"_errx",
	} {
		if _, ok := got[key]; ok {
			t.Fatalf("unexpected reserved key %q", key)
		}
	}
}

func TestRenderJSON_UnsupportedStack(t *testing.T) {
	root := With(
		&inspectionTestTracer{
			value: []string{"external stack"},
		},
	)

	got := renderTestJSON(t, root)

	if got["stack_status"] != "unsupported" {
		t.Fatal("unsupported stack was not reported")
	}

	if _, ok := got["stack_trace"]; ok {
		t.Fatal("unsupported stack produced synthetic frames")
	}
}

func TestRenderJSON_MessageTruncation(t *testing.T) {
	root := New(
		strings.Repeat("x", maxRenderMessageBytes+100),
	)

	got := renderTestJSON(t, root)

	message, ok := got["message"].(string)

	if !ok || len(message) != maxRenderMessageBytes {
		t.Fatal("message budget was not enforced")
	}

	diagnostics := requireRenderObject(
		t,
		got["_errx"],
	)

	if diagnostics["truncated"] != true ||
		diagnostics["message_limited"] != true {
		t.Fatal("message truncation was not reported")
	}
}

func TestRenderJSON_OwnStructuredCycle(t *testing.T) {
	root := &Error{
		origin: originWith,
	}

	root.err = root

	got := renderTestJSON(t, root)

	diagnostics := requireRenderObject(
		t,
		got["_errx"],
	)

	if diagnostics["truncated"] != true {
		t.Fatal("cycle was not reported")
	}

	if diagnostics["cycles"] != float64(1) {
		t.Fatal("unexpected cycle count")
	}

	if _, ok := got["cause"]; ok {
		t.Fatal("cycle was reconstructed during rendering")
	}
}

func TestRenderJSON_NestedMultiError(t *testing.T) {
	root := Join(
		New("first"),
		Join(
			New("second"),
			New("third"),
		),
	)

	got := renderTestJSON(t, root)

	if len(got) != 2 {
		t.Fatal("nested aggregate was flattened")
	}

	first := requireRenderObject(t, got["0"])

	if first["message"] != "first" {
		t.Fatal("first branch was lost")
	}

	nested := requireRenderObject(t, got["1"])

	if len(nested) != 2 {
		t.Fatal("nested branch structure was lost")
	}

	second := requireRenderObject(t, nested["0"])
	third := requireRenderObject(t, nested["1"])

	if second["message"] != "second" ||
		third["message"] != "third" {
		t.Fatal("nested branch order changed")
	}

	for _, branch := range []map[string]any{
		first,
		second,
		third,
	} {
		if _, ok := branch["stack_trace"]; !ok {
			t.Fatal("independent branch stack was lost")
		}
	}
}

func TestRenderJSON_MixedErrorTree(t *testing.T) {
	root := Join(
		Wrap(
			errors.Join(
				New("database", "component", "db"),
				errors.New("timeout"),
			),
			"request failed",
			"request_id", "r-42",
		),
		With(
			Join(
				New("network", "component", "net"),
				errors.New("unavailable"),
			),
			"batch_id", "b-42",
		),
	)

	got := renderTestJSON(t, root)

	first := requireRenderObject(t, got["0"])
	second := requireRenderObject(t, got["1"])

	if first["request_id"] != "r-42" {
		t.Fatal("first shared context was lost")
	}

	if second["batch_id"] != "b-42" {
		t.Fatal("second shared context was lost")
	}

	if _, ok := first["batch_id"]; ok {
		t.Fatal("second context leaked into first branch")
	}

	if _, ok := second["request_id"]; ok {
		t.Fatal("first context leaked into second branch")
	}

	firstCause := requireRenderObject(t, first["cause"])
	secondCause := requireRenderObject(t, second["cause"])

	db := requireRenderObject(t, firstCause["0"])
	network := requireRenderObject(t, secondCause["0"])

	if db["component"] != "db" ||
		network["component"] != "net" {
		t.Fatal("independent component context was lost")
	}

	if firstCause["1"] != "timeout" ||
		secondCause["1"] != "unavailable" {
		t.Fatal("plain error branches were lost")
	}

	for _, branch := range []map[string]any{
		first,
		second,
		db,
		network,
	} {
		if _, ok := branch["stack_trace"]; !ok {
			t.Fatal("independent context stack was lost")
		}
	}
}

func TestRenderJSON_OriginalBranchIndices(t *testing.T) {
	aggregate := &snapshotTestMulti{
		children: []error{
			nil,
			errors.New("first"),
			nil,
			errors.New("second"),
		},
	}

	got := renderTestJSON(t, With(aggregate))

	cause := requireRenderObject(t, got["cause"])

	if len(cause) != 2 {
		t.Fatal("unexpected branch count")
	}

	if cause["1"] != "first" ||
		cause["3"] != "second" {
		t.Fatal("original branch indices were not preserved")
	}

	if _, ok := got["_errx"]; ok {
		t.Fatal("nil branches incorrectly imply truncation")
	}
}

func TestRenderJSON_SharedChild(t *testing.T) {
	shared := New(
		"shared failure",
		"component", "database",
	)

	root := Join(
		With(shared, "branch", "first"),
		With(shared, "branch", "second"),
	)

	got := renderTestJSON(t, root)

	for i, want := range []string{"first", "second"} {
		key := []string{"0", "1"}[i]
		branch := requireRenderObject(t, got[key])

		if branch["branch"] != want {
			t.Fatal("independent branch context was lost")
		}

		if branch["component"] != "database" {
			t.Fatal("shared child context was lost")
		}

		if _, ok := branch["stack_trace"]; !ok {
			t.Fatal("shared child stack was lost")
		}

		cause := requireRenderObject(t, branch["cause"])

		if _, ok := cause["branch"]; ok {
			t.Fatal("outer branch context leaked into child")
		}
	}

	if _, ok := got["_errx"]; ok {
		t.Fatal("shared child was mistaken for a cycle")
	}
}

type renderTestExternalAggregate struct {
	children []error
}

func (*renderTestExternalAggregate) Error() string {
	return "external aggregate"
}

func (e *renderTestExternalAggregate) Unwrap() []error {
	return e.children
}

func (*renderTestExternalAggregate) Attrs() []slog.Attr {
	return []slog.Attr{
		slog.String("0", "numeric user attribute"),
		slog.String("component", "aggregate"),
	}
}

func (*renderTestExternalAggregate) StackFrames() []StackFrame {
	return []StackFrame{
		{
			Function: "aggregate",
			File:     "aggregate.go",
			Line:     42,
		},
	}
}

func TestRenderJSON_ExternalAggregateContext(t *testing.T) {
	root := Join(
		&renderTestExternalAggregate{
			children: []error{
				New("child", "component", "child"),
			},
		},
	)

	got := renderTestJSON(t, root)

	aggregate := requireRenderObject(t, got["0"])
	attrs := requireRenderObject(t, aggregate["attrs"])
	child := requireRenderObject(t, aggregate["0"])

	if attrs["0"] != "numeric user attribute" {
		t.Fatal("numeric user attribute was lost")
	}

	if attrs["component"] != "aggregate" {
		t.Fatal("aggregate context was lost")
	}

	if child["component"] != "child" {
		t.Fatal("aggregate context leaked into child")
	}

	if _, ok := aggregate["stack_trace"]; !ok {
		t.Fatal("aggregate stack was lost")
	}

	if _, ok := child["stack_trace"]; !ok {
		t.Fatal("independent child stack was lost")
	}
}

type renderTestForeignLogValuer struct {
	calls int
}

func (*renderTestForeignLogValuer) Error() string {
	return "foreign error"
}

func (e *renderTestForeignLogValuer) LogValue() slog.Value {
	e.calls++

	return slog.GroupValue(
		slog.String("foreign", "uncontrolled value"),
	)
}

func TestRenderJSON_ForeignLogValuerBoundary(t *testing.T) {
	foreign := &renderTestForeignLogValuer{}

	got := renderTestJSON(t, Join(foreign))

	branch := requireRenderObject(t, got["0"])

	if branch["message"] != "foreign error" {
		t.Fatal("foreign error message was lost")
	}

	if foreign.calls != 0 {
		t.Fatal("foreign LogValuer escaped rendering boundary")
	}

	if _, ok := branch["foreign"]; ok {
		t.Fatal("foreign diagnostic representation was delegated")
	}
}

func TestRenderJSON_GlobalNodeBudget(t *testing.T) {
	left := make([]error, maxTraversalNodes/2)
	right := make([]error, maxTraversalNodes/2)

	for i := range left {
		left[i] = errors.New("left")
		right[i] = errors.New("right")
	}

	got := renderTestJSON(
		t,
		Join(
			Join(left...),
			Join(right...),
		),
	)

	first := requireRenderObject(t, got["0"])
	second := requireRenderObject(t, got["1"])

	if len(first) != len(left) {
		t.Fatal("first branch was unexpectedly truncated")
	}

	wantSecond := maxTraversalNodes - 3 - len(left)

	if len(second) != wantSecond {
		t.Fatalf(
			"second branch count = %d, want %d",
			len(second),
			wantSecond,
		)
	}

	diagnostics := requireRenderObject(t, got["_errx"])

	if diagnostics["node_limited"] != true ||
		diagnostics["truncated"] != true {
		t.Fatal("global node truncation was not reported")
	}
}

func TestRenderJSON_PlainBranchMessageBudget(t *testing.T) {
	message := strings.Repeat(
		"x",
		maxRenderMessageBytes+100,
	)

	root := Join(errors.New(message))

	got := renderTestJSON(t, root)

	branch, ok := got["0"].(string)

	if !ok {
		t.Fatal("plain branch must remain a string")
	}

	if len(branch) != maxRenderMessageBytes {
		t.Fatalf(
			"branch message length = %d, want %d",
			len(branch),
			maxRenderMessageBytes,
		)
	}

	diagnostics := requireRenderObject(t, got["_errx"])

	if diagnostics["message_limited"] != true ||
		diagnostics["truncated"] != true {
		t.Fatal("plain branch truncation was not reported")
	}
}

type renderTestCountingError struct {
	calls int
}

func (e *renderTestCountingError) Error() string {
	e.calls++
	return "counted failure"
}

func TestRenderJSON_PlainBranchEvaluatedOnce(t *testing.T) {
	plain := &renderTestCountingError{}

	got := renderTestJSON(t, Join(plain))

	if got["0"] != "counted failure" {
		t.Fatal("plain error message was lost")
	}

	if plain.calls != 1 {
		t.Fatalf(
			"Error called %d times, want 1",
			plain.calls,
		)
	}
}

type renderTestJSONMarshalerError struct {
	marshalCalls int
}

func (*renderTestJSONMarshalerError) Error() string {
	return "diagnostic failure"
}

func (e *renderTestJSONMarshalerError) MarshalJSON() ([]byte, error) {
	e.marshalCalls++

	return []byte(`{"unexpected":"foreign representation"}`), nil
}

func TestRenderJSON_PlainBranchMarshalerBoundary(t *testing.T) {
	plain := &renderTestJSONMarshalerError{}

	got := renderTestJSON(t, Join(plain))

	if got["0"] != "diagnostic failure" {
		t.Fatal("plain error representation was replaced")
	}

	if plain.marshalCalls != 0 {
		t.Fatal("foreign JSON marshaler escaped rendering boundary")
	}
}
