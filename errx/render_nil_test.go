package errx

import (
	"errors"
	"log/slog"
	"testing"
)

type renderNilTestLinear struct{}

func (*renderNilTestLinear) Error() string {
	panic("typed-nil Error called")
}

func (*renderNilTestLinear) Unwrap() error {
	panic("typed-nil Unwrap called")
}

func (*renderNilTestLinear) Attrs() []slog.Attr {
	panic("typed-nil Attrs called")
}

func (*renderNilTestLinear) StackFrames() []StackFrame {
	panic("typed-nil StackFrames called")
}

func (*renderNilTestLinear) StackTrace() any {
	panic("typed-nil StackTrace called")
}

func (*renderNilTestLinear) LogValue() slog.Value {
	panic("typed-nil LogValue called")
}

type renderNilTestMulti struct{}

func (*renderNilTestMulti) Error() string {
	panic("typed-nil aggregate Error called")
}

func (*renderNilTestMulti) Unwrap() []error {
	panic("typed-nil aggregate Unwrap called")
}

func TestRenderTypedNil_Snapshot(t *testing.T) {
	var linear *renderNilTestLinear
	var multi *renderNilTestMulti
	var ownError *Error
	var ownMulti *MultiError

	for _, tt := range []struct {
		name string
		root error
	}{
		{name: "external linear", root: linear},
		{name: "external multi", root: multi},
		{name: "own error", root: ownError},
		{name: "own multi", root: ownMulti},
	} {
		t.Run(tt.name, func(t *testing.T) {
			snapshot := buildRenderSnapshot(tt.root)

			if len(snapshot.nodes) != 1 {
				t.Fatal("typed-nil root was lost")
			}

			if len(snapshot.nodes[0].children) != 0 {
				t.Fatal("typed-nil node must be terminal")
			}

			if snapshot.incomplete() {
				t.Fatal("typed nil is not traversal truncation")
			}

			requireSnapshotConsistency(t, snapshot)
		})
	}
}

func TestRenderTypedNil_Evaluation(t *testing.T) {
	var linear *renderNilTestLinear
	var multi *renderNilTestMulti
	var ownError *Error
	var ownMulti *MultiError

	for _, root := range []error{
		linear,
		multi,
		ownError,
		ownMulti,
	} {
		got := evaluateTestError(root)

		if len(got.nodes) != 1 {
			t.Fatal("typed-nil diagnostic node was lost")
		}

		node := got.nodes[0]

		if node.message != renderTypedNilMessage {
			t.Fatal("typed-nil message was not preserved")
		}

		if len(node.attrs) != 0 ||
			node.stack.present ||
			len(node.stack.frames) != 0 {
			t.Fatal("typed-nil node produced synthetic context")
		}
	}
}

func TestRenderTypedNil_IndependentBranches(t *testing.T) {
	var linear *renderNilTestLinear
	var multi *renderNilTestMulti
	var ownError *Error
	var ownMulti *MultiError

	root := Join(
		linear,
		multi,
		ownError,
		ownMulti,
		errors.New("independent failure"),
	)

	got := renderTestJSON(t, root)

	if len(got) != 5 {
		t.Fatal("typed-nil branch positions were lost")
	}

	for _, key := range []string{"0", "1", "2", "3"} {
		branch := requireRenderObject(t, got[key])

		if branch["message"] != renderTypedNilMessage {
			t.Fatalf("unexpected typed-nil branch %s", key)
		}
	}

	if got["4"] != "independent failure" {
		t.Fatal("typed-nil branch affected independent sibling")
	}
}

func TestRenderTypedNil_OwnRoot(t *testing.T) {
	var structured *Error
	var aggregate *MultiError

	for _, root := range []error{
		structured,
		aggregate,
	} {
		got := renderTestJSON(t, root)

		if got["message"] != renderTypedNilMessage {
			t.Fatal("typed-nil root was not rendered")
		}

		if _, ok := got["_errx"]; ok {
			t.Fatal("unexpected truncation diagnostics")
		}
	}
}

func TestRenderTypedNil_NativeIdentity(t *testing.T) {
	var original *renderNilTestLinear

	root := Join(original)

	children := root.(interface {
		Unwrap() []error
	}).Unwrap()

	if len(children) != 1 {
		t.Fatal("typed-nil error was removed from native chain")
	}

	//nolint:errorlint // Verify the exact original interface identity.
	if children[0] != original {
		t.Fatal("typed-nil identity was changed")
	}

	if !errors.Is(root, original) {
		t.Fatal("native error identity was lost")
	}
}
