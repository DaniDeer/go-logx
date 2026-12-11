package errx

import (
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"testing"
)

type attrsTestLink struct {
	next  error
	attrs []slog.Attr
}

func (*attrsTestLink) Error() string {
	return "attribute link"
}

func (e *attrsTestLink) Unwrap() error {
	return e.next
}

func (e *attrsTestLink) Attrs() []slog.Attr {
	return e.attrs
}

type attrsTestMulti struct {
	children []error
	attrs    []slog.Attr
}

func (*attrsTestMulti) Error() string {
	return "attribute multi-error"
}

func (e *attrsTestMulti) Unwrap() []error {
	return e.children
}

func (e *attrsTestMulti) Attrs() []slog.Attr {
	return e.attrs
}

type attrsTestNonComparable struct {
	attrs []slog.Attr
}

func (attrsTestNonComparable) Error() string {
	return "non-comparable attribute error"
}

func (e attrsTestNonComparable) Attrs() []slog.Attr {
	return e.attrs
}

type attrsTestUnvisited struct{}

func (attrsTestUnvisited) Error() string {
	return "unvisited branch"
}

func (attrsTestUnvisited) Attrs() []slog.Attr {
	panic("independent branch must not be visited")
}

type attrsTestBoundary struct{}

func (attrsTestBoundary) Error() string {
	return "multi-error boundary"
}

func (attrsTestBoundary) Attrs() []slog.Attr {
	return []slog.Attr{
		slog.String("boundary", "shared"),
	}
}

func (attrsTestBoundary) Unwrap() []error {
	panic("multi-error boundary must not be unwrapped")
}

func TestAttrs_NativeLinearWrapper(t *testing.T) {
	inner := New(
		"inner",
		"component", "db",
		"operation", "query",
	)

	root := fmt.Errorf("native wrapper: %w", inner)

	assertAttrs(t, Attrs(root), []slog.Attr{
		slog.String("component", "db"),
		slog.String("operation", "query"),
	})
}

func TestAttrs_IndependentBranches(t *testing.T) {
	for _, tt := range []struct {
		name string
		join func(...error) error
	}{
		{name: "native", join: errors.Join},
		{name: "errx", join: Join},
	} {
		t.Run(tt.name, func(t *testing.T) {
			left := New(
				"database failure",
				"component", "db",
				"db.query", "select",
			)

			right := New(
				"network failure",
				"component", "network",
				"network.protocol", "tcp",
			)

			root := tt.join(left, right)

			assertAttrs(t, Attrs(root), nil)

			assertAttrs(t, Attrs(left), []slog.Attr{
				slog.String("component", "db"),
				slog.String("db.query", "select"),
			})

			assertAttrs(t, Attrs(right), []slog.Attr{
				slog.String("component", "network"),
				slog.String("network.protocol", "tcp"),
			})
		})
	}
}

func TestAttrs_SharedContextAboveBranches(t *testing.T) {
	left := New(
		"database failure",
		"component", "db",
		"db.query", "select",
	)

	right := New(
		"network failure",
		"component", "network",
		"network.protocol", "tcp",
	)

	joined := errors.Join(left, right)

	inner := With(
		joined,
		"component", "worker",
		"runtime.id", 42,
	)

	root := Wrap(
		inner,
		"batch failed",
		"component", "scheduler",
		"operation", "cleanup",
	)

	assertAttrs(t, Attrs(root), []slog.Attr{
		slog.String("component", "scheduler"),
		slog.String("operation", "cleanup"),
		slog.Int("runtime.id", 42),
	})
}

func TestAttrs_NestedMultiErrors(t *testing.T) {
	left := New("left", "left", true)
	right := New("right", "right", true)
	third := New("third", "third", true)

	nested := Join(
		errors.Join(left, right),
		third,
	)

	root := With(nested, "operation", "batch")

	assertAttrs(t, Attrs(root), []slog.Attr{
		slog.String("operation", "batch"),
	})

	assertAttrs(t, Attrs(nested), nil)
}

func TestAttrs_SingleChildMultiError(t *testing.T) {
	for _, tt := range []struct {
		name string
		join func(...error) error
	}{
		{name: "native", join: errors.Join},
		{name: "errx", join: Join},
	} {
		t.Run(tt.name, func(t *testing.T) {
			child := New("child", "child", true)

			joined := tt.join(child)

			assertAttrs(t, Attrs(joined), nil)

			root := With(joined, "shared", true)

			assertAttrs(t, Attrs(root), []slog.Attr{
				slog.Bool("shared", true),
			})
		})
	}
}

func TestAttrs_ExternalMultiErrorOwnAttributes(t *testing.T) {
	joined := &attrsTestMulti{
		children: []error{
			New("left", "left", true),
			New("right", "right", true),
		},
		attrs: []slog.Attr{
			slog.String("component", "aggregate"),
			slog.Int("failed", 2),
		},
	}

	assertAttrs(t, Attrs(joined), []slog.Attr{
		slog.String("component", "aggregate"),
		slog.Int("failed", 2),
	})

	root := With(joined, "component", "scheduler")

	assertAttrs(t, Attrs(root), []slog.Attr{
		slog.String("component", "scheduler"),
		slog.Int("failed", 2),
	})
}

func TestAttrs_IndependentBranchesNotVisited(t *testing.T) {
	root := errors.Join(
		attrsTestUnvisited{},
		attrsTestUnvisited{},
	)

	assertAttrs(t, Attrs(root), nil)
}

func TestAttrs_MultiBoundaryNotUnwrapped(t *testing.T) {
	assertAttrs(t, Attrs(attrsTestBoundary{}), []slog.Attr{
		slog.String("boundary", "shared"),
	})
}

func TestAttrs_SelfCycle(t *testing.T) {
	root := &attrsTestLink{
		attrs: []slog.Attr{
			slog.String("component", "cyclic"),
		},
	}

	root.next = root

	assertAttrs(t, Attrs(root), []slog.Attr{
		slog.String("component", "cyclic"),
	})
}

func TestAttrs_MultiNodeCycle(t *testing.T) {
	first := &attrsTestLink{
		attrs: []slog.Attr{
			slog.String("component", "outer"),
		},
	}

	second := &attrsTestLink{
		attrs: []slog.Attr{
			slog.String("component", "inner"),
			slog.String("operation", "read"),
		},
	}

	first.next = second
	second.next = first

	assertAttrs(t, Attrs(first), []slog.Attr{
		slog.String("component", "outer"),
		slog.String("operation", "read"),
	})
}

func TestAttrs_NonComparableError(t *testing.T) {
	root := attrsTestNonComparable{
		attrs: []slog.Attr{
			slog.String("component", "external"),
		},
	}

	assertAttrs(t, Attrs(root), []slog.Attr{
		slog.String("component", "external"),
	})
}

func TestAttrs_DepthLimitedExtraction(t *testing.T) {
	var root error = &attrsTestLink{
		attrs: []slog.Attr{
			slog.Bool("beyond_limit", true),
		},
	}

	for i := range maxTraversalDepth {
		root = &attrsTestLink{
			next: root,
			attrs: []slog.Attr{
				slog.Int("depth_marker", i),
			},
		}
	}

	assertAttrs(t, Attrs(root), []slog.Attr{
		slog.Int("depth_marker", maxTraversalDepth-1),
	})
}

func TestAttrs_ExternalAttributeOwnership(t *testing.T) {
	source := []slog.Attr{
		slog.String("component", "original"),
	}

	root := &attrsTestLink{
		attrs: source,
	}

	got := Attrs(root)

	assertAttrs(t, got, []slog.Attr{
		slog.String("component", "original"),
	})

	got[0] = slog.String("component", "modified")

	assertAttrs(t, source, []slog.Attr{
		slog.String("component", "original"),
	})

	assertAttrs(t, Attrs(root), []slog.Attr{
		slog.String("component", "original"),
	})
}

func TestAttrs_GroupMergeSemantics(t *testing.T) {
	inner := New(
		"inner",
		slog.Group(
			"request",
			slog.String("path", "/inner"),
			slog.String("method", "GET"),
		),
		slog.Group(
			"",
			slog.String("component", "inner"),
			slog.Int("runtime.id", 42),
		),
	)

	root := Wrap(
		inner,
		"outer",
		slog.Group(
			"request",
			slog.String("path", "/outer"),
		),
		slog.String("component", "outer"),
		slog.Group("empty"),
	)

	assertAttrs(t, Attrs(root), []slog.Attr{
		slog.Group(
			"request",
			slog.String("path", "/outer"),
		),
		slog.String("component", "outer"),
		slog.Int("runtime.id", 42),
	})
}

func TestAttrs_ConcurrentExtraction(t *testing.T) {
	joined := errors.Join(
		New("left", "left", true),
		New("right", "right", true),
	)

	root := With(
		joined,
		"component", "scheduler",
		"runtime.id", 42,
	)

	var wg sync.WaitGroup

	for range 16 {
		wg.Go(func() {
			for range 32 {
				got := Attrs(root)

				if len(got) != 2 {
					t.Errorf("got %d attrs, want 2", len(got))
					return
				}

				if !got[0].Equal(
					slog.String("component", "scheduler"),
				) || !got[1].Equal(
					slog.Int("runtime.id", 42),
				) {
					t.Errorf("unexpected attrs: %v", got)
					return
				}

				// Each extraction owns its returned outer slice.
				got[0] = slog.String("component", "modified")
			}
		})
	}

	wg.Wait()

	assertAttrs(t, Attrs(root), []slog.Attr{
		slog.String("component", "scheduler"),
		slog.Int("runtime.id", 42),
	})
}
