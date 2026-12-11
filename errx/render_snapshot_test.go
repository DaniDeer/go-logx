package errx

import (
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"sync"
	"testing"
)

type snapshotTestLink struct {
	next error
}

func (*snapshotTestLink) Error() string {
	return "snapshot link"
}

func (e *snapshotTestLink) Unwrap() error {
	return e.next
}

type snapshotTestMulti struct {
	children []error
}

func (*snapshotTestMulti) Error() string {
	return "snapshot multi-error"
}

func (e *snapshotTestMulti) Unwrap() []error {
	return e.children
}

// Diagnostic methods deliberately panic so that the test
// detects accidental evaluation during structural capture.
type snapshotTestDiagnosticBoundary struct {
	next error
}

func (*snapshotTestDiagnosticBoundary) Error() string {
	panic("snapshot must not evaluate Error")
}

func (*snapshotTestDiagnosticBoundary) Attrs() []slog.Attr {
	panic("snapshot must not evaluate Attrs")
}

func (*snapshotTestDiagnosticBoundary) StackFrames() []StackFrame {
	panic("snapshot must not evaluate StackFrames")
}

func (*snapshotTestDiagnosticBoundary) StackTrace() any {
	panic("snapshot must not evaluate StackTrace")
}

func (*snapshotTestDiagnosticBoundary) LogValue() slog.Value {
	panic("snapshot must not evaluate LogValue")
}

func (e *snapshotTestDiagnosticBoundary) Unwrap() error {
	return e.next
}

type snapshotTestPosition struct {
	parent   int
	depth    int
	branch   int
	multi    bool
	children []int
}

func requireSnapshotPositions(
	t *testing.T,
	snapshot renderSnapshot,
	want []snapshotTestPosition,
) {
	t.Helper()

	if len(snapshot.nodes) != len(want) {
		t.Fatalf(
			"got %d nodes, want %d",
			len(snapshot.nodes),
			len(want),
		)
	}

	if snapshot.result.nodes != len(snapshot.nodes) {
		t.Fatal("snapshot node count is inconsistent")
	}

	for i, expected := range want {
		node := snapshot.nodes[i]

		if node.index != i {
			t.Fatalf(
				"node index = %d, want %d",
				node.index,
				i,
			)
		}

		actual := snapshotTestPosition{
			parent:   node.parent,
			depth:    node.depth,
			branch:   node.branch,
			multi:    node.multi,
			children: node.children,
		}

		if !reflect.DeepEqual(actual, expected) {
			t.Fatalf(
				"node %d = %+v, want %+v",
				i,
				actual,
				expected,
			)
		}
	}
}

// requireSnapshotConsistency checks structural invariants
// independently of the particular tree being tested.
func requireSnapshotConsistency(
	t *testing.T,
	snapshot renderSnapshot,
) {
	t.Helper()

	if len(snapshot.nodes) > maxTraversalNodes {
		t.Fatal("snapshot node budget exceeded")
	}

	if snapshot.result.nodes != len(snapshot.nodes) {
		t.Fatal("inconsistent traversal node count")
	}

	parents := make([]int, len(snapshot.nodes))

	for i, node := range snapshot.nodes {
		if node.index != i {
			t.Fatal("inconsistent node index")
		}

		if node.depth < 0 ||
			node.depth >= maxTraversalDepth {
			t.Fatal("invalid node depth")
		}

		if i == 0 {
			if node.parent != -1 ||
				node.branch != -1 ||
				node.depth != 0 {
				t.Fatal("invalid root position")
			}
		} else if node.parent < 0 ||
			node.parent >= i {
			t.Fatal("invalid parent index")
		}

		if !node.multi && len(node.children) > 1 {
			t.Fatal("linear node has multiple children")
		}

		lastBranch := -1

		for _, childIndex := range node.children {
			if childIndex <= i ||
				childIndex >= len(snapshot.nodes) {
				t.Fatal("invalid child index")
			}

			child := snapshot.nodes[childIndex]

			if child.parent != i {
				t.Fatal("inconsistent child parent")
			}

			if child.depth != node.depth+1 {
				t.Fatal("inconsistent child depth")
			}

			if node.multi {
				if child.branch <= lastBranch {
					t.Fatal("branch order was not preserved")
				}

				lastBranch = child.branch
			} else if child.branch != -1 {
				t.Fatal("linear child has branch index")
			}

			parents[childIndex]++
		}
	}

	for i := 1; i < len(parents); i++ {
		if parents[i] != 1 {
			t.Fatalf(
				"node %d has %d parent references",
				i,
				parents[i],
			)
		}
	}
}

func TestRenderSnapshot_Nil(t *testing.T) {
	snapshot := buildRenderSnapshot(nil)

	if len(snapshot.nodes) != 0 {
		t.Fatal("nil error produced snapshot nodes")
	}

	if snapshot.result != (traversalResult{}) {
		t.Fatalf(
			"unexpected traversal result: %+v",
			snapshot.result,
		)
	}

	if snapshot.incomplete() {
		t.Fatal("nil snapshot is not incomplete")
	}
}

func TestRenderSnapshot_SingleError(t *testing.T) {
	root := errors.New("failure")

	snapshot := buildRenderSnapshot(root)

	requireSnapshotPositions(
		t,
		snapshot,
		[]snapshotTestPosition{
			{
				parent: -1,
				depth:  0,
				branch: -1,
			},
		},
	)

	//nolint:errorlint // Verify exact snapshot error identity.
	if snapshot.nodes[0].err != root {
		t.Fatal("root identity was not preserved")
	}

	if snapshot.incomplete() {
		t.Fatal("complete snapshot marked incomplete")
	}
}

func TestRenderSnapshot_LinearChain(t *testing.T) {
	leaf := errors.New("leaf")

	root := &snapshotTestLink{
		next: &snapshotTestLink{
			next: leaf,
		},
	}

	snapshot := buildRenderSnapshot(root)

	requireSnapshotPositions(
		t,
		snapshot,
		[]snapshotTestPosition{
			{
				parent:   -1,
				depth:    0,
				branch:   -1,
				children: []int{1},
			},
			{
				parent:   0,
				depth:    1,
				branch:   -1,
				children: []int{2},
			},
			{
				parent: 1,
				depth:  2,
				branch: -1,
			},
		},
	)

	requireSnapshotConsistency(t, snapshot)

	if snapshot.incomplete() {
		t.Fatal("complete chain marked incomplete")
	}
}

func TestRenderSnapshot_MultiError(t *testing.T) {
	for _, tt := range []struct {
		name string
		join func(...error) error
	}{
		{name: "native", join: errors.Join},
		{name: "errx", join: Join},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root := tt.join(
				errors.New("first"),
				errors.New("second"),
			)

			snapshot := buildRenderSnapshot(root)

			requireSnapshotPositions(
				t,
				snapshot,
				[]snapshotTestPosition{
					{
						parent:   -1,
						depth:    0,
						branch:   -1,
						multi:    true,
						children: []int{1, 2},
					},
					{
						parent: 0,
						depth:  1,
						branch: 0,
					},
					{
						parent: 0,
						depth:  1,
						branch: 1,
					},
				},
			)

			requireSnapshotConsistency(t, snapshot)

			if snapshot.incomplete() {
				t.Fatal("complete tree marked incomplete")
			}
		})
	}
}

func TestRenderSnapshot_NestedMixedTree(t *testing.T) {
	root := Join(
		errors.New("first"),
		errors.Join(
			errors.New("second"),
			errors.New("third"),
		),
	)

	snapshot := buildRenderSnapshot(root)

	requireSnapshotPositions(
		t,
		snapshot,
		[]snapshotTestPosition{
			{
				parent:   -1,
				depth:    0,
				branch:   -1,
				multi:    true,
				children: []int{1, 2},
			},
			{
				parent: 0,
				depth:  1,
				branch: 0,
			},
			{
				parent:   0,
				depth:    1,
				branch:   1,
				multi:    true,
				children: []int{3, 4},
			},
			{
				parent: 2,
				depth:  2,
				branch: 0,
			},
			{
				parent: 2,
				depth:  2,
				branch: 1,
			},
		},
	)

	requireSnapshotConsistency(t, snapshot)

	if snapshot.incomplete() {
		t.Fatal("complete tree marked incomplete")
	}
}

func TestRenderSnapshot_OriginalBranchIndices(t *testing.T) {
	root := &snapshotTestMulti{
		children: []error{
			nil,
			errors.New("first"),
			nil,
			errors.New("second"),
		},
	}

	snapshot := buildRenderSnapshot(root)

	requireSnapshotPositions(
		t,
		snapshot,
		[]snapshotTestPosition{
			{
				parent:   -1,
				depth:    0,
				branch:   -1,
				multi:    true,
				children: []int{1, 2},
			},
			{
				parent: 0,
				depth:  1,
				branch: 1,
			},
			{
				parent: 0,
				depth:  1,
				branch: 3,
			},
		},
	)

	requireSnapshotConsistency(t, snapshot)

	if snapshot.incomplete() {
		t.Fatal("nil children must not imply truncation")
	}
}

func TestRenderSnapshot_SharedChild(t *testing.T) {
	shared := errors.New("shared")

	root := Join(shared, shared)

	snapshot := buildRenderSnapshot(root)

	requireSnapshotConsistency(t, snapshot)

	if len(snapshot.nodes) != 3 {
		t.Fatal("shared child was incorrectly deduplicated")
	}

	//nolint:errorlint // Verify exact shared child identity.
	if snapshot.nodes[1].err != shared ||
		snapshot.nodes[2].err != shared {
		t.Fatal("shared child identity was lost")
	}

	if snapshot.nodes[1].branch != 0 ||
		snapshot.nodes[2].branch != 1 {
		t.Fatal("independent branch positions were lost")
	}

	if snapshot.incomplete() {
		t.Fatal("shared child was mistaken for a cycle")
	}
}

func TestRenderSnapshot_Cycle(t *testing.T) {
	first := &snapshotTestLink{}
	second := &snapshotTestLink{}

	first.next = second
	second.next = first

	snapshot := buildRenderSnapshot(first)

	requireSnapshotConsistency(t, snapshot)

	if len(snapshot.nodes) != 2 {
		t.Fatal("unexpected cyclic snapshot size")
	}

	if snapshot.result.cycles != 1 {
		t.Fatal("cycle was not recorded")
	}

	if !snapshot.incomplete() {
		t.Fatal("cyclic snapshot must be incomplete")
	}
}

func TestRenderSnapshot_CyclicBranch(t *testing.T) {
	cycle := &snapshotTestLink{}
	cycle.next = cycle

	sibling := errors.New("independent sibling")

	root := Join(cycle, sibling)

	snapshot := buildRenderSnapshot(root)

	requireSnapshotConsistency(t, snapshot)

	if len(snapshot.nodes) != 3 {
		t.Fatal("unexpected snapshot size")
	}

	if snapshot.result.cycles != 1 {
		t.Fatal("branch cycle was not recorded")
	}

	//nolint:errorlint // Verify the independent sibling identity.
	if snapshot.nodes[2].err != sibling {
		t.Fatal("cycle prevented independent sibling capture")
	}

	if !snapshot.incomplete() {
		t.Fatal("cycle must mark snapshot incomplete")
	}
}

func TestRenderSnapshot_DepthBudget(t *testing.T) {
	root := errors.New("leaf")

	for range maxTraversalDepth {
		root = &snapshotTestLink{next: root}
	}

	snapshot := buildRenderSnapshot(root)

	requireSnapshotConsistency(t, snapshot)

	if len(snapshot.nodes) != maxTraversalDepth {
		t.Fatal("unexpected depth-limited snapshot size")
	}

	if !snapshot.result.depthLimited ||
		!snapshot.incomplete() {
		t.Fatal("depth truncation was not recorded")
	}
}

func TestRenderSnapshot_ExactDepthBudget(t *testing.T) {
	root := errors.New("leaf")

	for range maxTraversalDepth - 1 {
		root = &snapshotTestLink{next: root}
	}

	snapshot := buildRenderSnapshot(root)

	requireSnapshotConsistency(t, snapshot)

	if len(snapshot.nodes) != maxTraversalDepth {
		t.Fatal("exact depth budget was not used")
	}

	if snapshot.incomplete() {
		t.Fatal("exact depth budget falsely reports truncation")
	}
}

func TestRenderSnapshot_GlobalNodeBudget(t *testing.T) {
	left := make([]error, maxTraversalNodes/2)
	right := make([]error, maxTraversalNodes/2)

	for i := range left {
		left[i] = errors.New("left")
		right[i] = errors.New("right")
	}

	root := Join(
		Join(left...),
		Join(right...),
	)

	snapshot := buildRenderSnapshot(root)

	requireSnapshotConsistency(t, snapshot)

	if len(snapshot.nodes) != maxTraversalNodes {
		t.Fatal("global node budget was not enforced")
	}

	if !snapshot.result.nodeLimited ||
		!snapshot.incomplete() {
		t.Fatal("node truncation was not recorded")
	}
}

func TestRenderSnapshot_GlobalEdgeBudget(t *testing.T) {
	children := make([]error, maxTraversalEdges*2)

	children[maxTraversalEdges-1] =
		errors.New("last visible")

	children[maxTraversalEdges] =
		errors.New("beyond budget")

	root := &snapshotTestMulti{
		children: children,
	}

	snapshot := buildRenderSnapshot(root)

	requireSnapshotConsistency(t, snapshot)

	if len(snapshot.nodes) != 2 {
		t.Fatal("unexpected edge-limited snapshot size")
	}

	if snapshot.nodes[1].branch != maxTraversalEdges-1 {
		t.Fatal("original branch index was lost")
	}

	if !snapshot.result.edgeLimited ||
		!snapshot.incomplete() {
		t.Fatal("edge truncation was not recorded")
	}
}

func TestRenderSnapshot_NoDiagnosticEvaluation(t *testing.T) {
	root := &snapshotTestDiagnosticBoundary{
		next: &snapshotTestDiagnosticBoundary{},
	}

	snapshot := buildRenderSnapshot(root)

	requireSnapshotConsistency(t, snapshot)

	if len(snapshot.nodes) != 2 {
		t.Fatal("diagnostic boundary was not captured")
	}

	if snapshot.incomplete() {
		t.Fatal("complete snapshot marked incomplete")
	}
}

func TestRenderSnapshot_IndependentOwnership(t *testing.T) {
	root := Join(
		errors.New("first"),
		errors.New("second"),
	)

	first := buildRenderSnapshot(root)
	second := buildRenderSnapshot(root)

	first.nodes[0].children[0] = -1
	first.nodes[1].parent = -1

	requireSnapshotConsistency(t, second)

	third := buildRenderSnapshot(root)

	requireSnapshotConsistency(t, third)

	if !reflect.DeepEqual(second, third) {
		t.Fatal("snapshot mutation affected later capture")
	}
}

func TestRenderSnapshot_NativeConstructorEdges(t *testing.T) {
	original := errors.New("original")

	for _, tt := range []struct {
		name string
		root error
		want int
	}{
		{
			name: "new",
			root: New("failure"),
			want: 2,
		},
		{
			name: "wrap",
			root: Wrap(original, "wrapped"),
			want: 3,
		},
		{
			name: "with",
			root: With(original),
			want: 2,
		},
		{
			name: "with native wrapper",
			root: With(
				fmt.Errorf("native: %w", original),
			),
			want: 3,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			snapshot := buildRenderSnapshot(tt.root)

			requireSnapshotConsistency(t, snapshot)

			if len(snapshot.nodes) != tt.want {
				t.Fatalf(
					"got %d native nodes, want %d",
					len(snapshot.nodes),
					tt.want,
				)
			}

			if snapshot.incomplete() {
				t.Fatal("complete chain marked incomplete")
			}
		})
	}
}

func TestRenderSnapshot_IncompleteDiagnostics(t *testing.T) {
	for _, tt := range []struct {
		name   string
		result traversalResult
		want   bool
	}{
		{name: "complete"},
		{
			name:   "cycle",
			result: traversalResult{cycles: 1},
			want:   true,
		},
		{
			name:   "depth",
			result: traversalResult{depthLimited: true},
			want:   true,
		},
		{
			name:   "nodes",
			result: traversalResult{nodeLimited: true},
			want:   true,
		},
		{
			name:   "edges",
			result: traversalResult{edgeLimited: true},
			want:   true,
		},
		{
			name:   "stopped",
			result: traversalResult{stopped: true},
			want:   true,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			snapshot := renderSnapshot{
				result: tt.result,
			}

			if got := snapshot.incomplete(); got != tt.want {
				t.Fatalf(
					"incomplete = %v, want %v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestRenderSnapshot_Concurrent(t *testing.T) {
	root := Join(
		New("first"),
		Wrap(errors.New("second"), "wrapped"),
		errors.Join(
			errors.New("third"),
			errors.New("fourth"),
		),
	)

	expected := buildRenderSnapshot(root)

	var wg sync.WaitGroup

	for range 16 {
		wg.Go(func() {
			for range 32 {
				got := buildRenderSnapshot(root)

				if !reflect.DeepEqual(got, expected) {
					t.Error("inconsistent concurrent snapshot")
					return
				}

				got.nodes[0].children[0] = -1
			}
		})
	}

	wg.Wait()

	requireSnapshotConsistency(t, expected)

	if !reflect.DeepEqual(
		buildRenderSnapshot(root),
		expected,
	) {
		t.Fatal("concurrent snapshots affected shared state")
	}
}
