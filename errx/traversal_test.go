package errx

import (
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"
)

type traversalTestLink struct {
	next error
}

func (*traversalTestLink) Error() string {
	return "link"
}

func (e *traversalTestLink) Unwrap() error {
	return e.next
}

type traversalTestMulti struct {
	children []error
}

func (*traversalTestMulti) Error() string {
	return "multi"
}

func (e *traversalTestMulti) Unwrap() []error {
	return e.children
}

type traversalTestNonComparable struct {
	children []error
}

func (traversalTestNonComparable) Error() string {
	return "non-comparable"
}

func (e traversalTestNonComparable) Unwrap() []error {
	return e.children
}

type traversalTestDynamicValue struct {
	value any
}

func (traversalTestDynamicValue) Error() string {
	return "dynamic value"
}

func collectTraversal(
	root error,
) ([]traversalNode, traversalResult) {
	var nodes []traversalNode

	result := walkErrorTree(root, func(node traversalNode) bool {
		nodes = append(nodes, node)
		return true
	})

	return nodes, result
}

func requireCompleteTraversal(
	t *testing.T,
	result traversalResult,
	wantNodes int,
) {
	t.Helper()

	want := traversalResult{
		nodes: wantNodes,
	}

	if result != want {
		t.Fatalf("result = %+v, want %+v", result, want)
	}
}

func TestTraversal_Nil(t *testing.T) {
	nodes, result := collectTraversal(nil)

	if len(nodes) != 0 {
		t.Fatalf("got %d nodes, want 0", len(nodes))
	}

	requireCompleteTraversal(t, result, 0)
}

func TestTraversal_SingleError(t *testing.T) {
	root := errors.New("root")

	nodes, result := collectTraversal(root)

	requireCompleteTraversal(t, result, 1)

	want := traversalNode{
		err:    root,
		index:  0,
		parent: -1,
		depth:  0,
		branch: -1,
	}

	if len(nodes) != 1 || nodes[0] != want {
		t.Fatalf("nodes = %+v, want %+v", nodes, want)
	}
}

func TestTraversal_LinearChain(t *testing.T) {
	leaf := errors.New("leaf")
	middle := fmt.Errorf("middle: %w", leaf)
	root := fmt.Errorf("root: %w", middle)

	nodes, result := collectTraversal(root)

	requireCompleteTraversal(t, result, 3)

	want := []traversalNode{
		{
			err: root, index: 0,
			parent: -1, depth: 0, branch: -1,
		},
		{
			err: middle, index: 1,
			parent: 0, depth: 1, branch: -1,
		},
		{
			err: leaf, index: 2,
			parent: 1, depth: 2, branch: -1,
		},
	}

	if !reflect.DeepEqual(nodes, want) {
		t.Fatalf("nodes = %+v, want %+v", nodes, want)
	}
}

func TestTraversal_Join(t *testing.T) {
	for _, tt := range []struct {
		name string
		join func(...error) error
	}{
		{name: "native", join: errors.Join},
		{name: "errx", join: Join},
	} {
		t.Run(tt.name, func(t *testing.T) {
			left := errors.New("left")
			right := errors.New("right")
			root := tt.join(left, right)

			nodes, result := collectTraversal(root)

			requireCompleteTraversal(t, result, 3)

			want := []traversalNode{
				{
					err: root, index: 0,
					parent: -1, depth: 0,
					branch: -1, multi: true,
				},
				{
					err: left, index: 1,
					parent: 0, depth: 1,
					branch: 0,
				},
				{
					err: right, index: 2,
					parent: 0, depth: 1,
					branch: 1,
				},
			}

			if !reflect.DeepEqual(nodes, want) {
				t.Fatalf("nodes = %+v, want %+v", nodes, want)
			}
		})
	}
}

func TestTraversal_NestedMixedTree(t *testing.T) {
	a := errors.New("a")
	b := errors.New("b")
	c := errors.New("c")

	left := fmt.Errorf("left: %w", a)
	right := errors.Join(b, c)
	root := Join(left, right)

	nodes, result := collectTraversal(root)

	requireCompleteTraversal(t, result, 6)

	want := []traversalNode{
		{
			err: root, index: 0,
			parent: -1, depth: 0,
			branch: -1, multi: true,
		},
		{
			err: left, index: 1,
			parent: 0, depth: 1,
			branch: 0,
		},
		{
			err: a, index: 2,
			parent: 1, depth: 2,
			branch: -1,
		},
		{
			err: right, index: 3,
			parent: 0, depth: 1,
			branch: 1, multi: true,
		},
		{
			err: b, index: 4,
			parent: 3, depth: 2,
			branch: 0,
		},
		{
			err: c, index: 5,
			parent: 3, depth: 2,
			branch: 1,
		},
	}

	if !reflect.DeepEqual(nodes, want) {
		t.Fatalf("nodes = %+v, want %+v", nodes, want)
	}
}

func TestTraversal_SelfCycle(t *testing.T) {
	root := &traversalTestLink{}
	root.next = root

	nodes, result := collectTraversal(root)

	want := traversalResult{
		nodes:  1,
		cycles: 1,
	}

	if len(nodes) != 1 || result != want {
		t.Fatalf("result = %+v, want %+v", result, want)
	}
}

func TestTraversal_MultiNodeCycle(t *testing.T) {
	first := &traversalTestLink{}
	second := &traversalTestLink{}

	first.next = second
	second.next = first

	nodes, result := collectTraversal(first)

	want := traversalResult{
		nodes:  2,
		cycles: 1,
	}

	if len(nodes) != 2 || result != want {
		t.Fatalf("result = %+v, want %+v", result, want)
	}
}

func TestTraversal_SharedChild(t *testing.T) {
	shared := errors.New("shared")

	left := &traversalTestLink{next: shared}
	right := &traversalTestLink{next: shared}

	root := errors.Join(left, right)

	nodes, result := collectTraversal(root)

	requireCompleteTraversal(t, result, 5)

	//nolint:errorlint // Verify exact shared child identity, not semantic equivalence.
	if nodes[2].err != shared || nodes[4].err != shared {
		t.Fatal("shared child must be visited in both branches")
	}

	if nodes[2].parent != 1 || nodes[4].parent != 3 {
		t.Fatal("shared child parent relationships were lost")
	}
}

func TestTraversal_NonComparable(t *testing.T) {
	root := traversalTestNonComparable{
		children: []error{
			errors.New("child"),
		},
	}

	nodes, result := collectTraversal(root)

	requireCompleteTraversal(t, result, 2)

	if len(nodes) != 2 || !nodes[0].multi {
		t.Fatalf("unexpected traversal: %+v", nodes)
	}
}

func TestTraversal_DynamicNonComparable(t *testing.T) {
	root := traversalTestDynamicValue{
		value: []int{1, 2, 3},
	}

	nodes, result := collectTraversal(root)

	requireCompleteTraversal(t, result, 1)

	if len(nodes) != 1 {
		t.Fatalf("got %d nodes, want 1", len(nodes))
	}
}

func TestTraversal_DepthLimit(t *testing.T) {
	root := errors.New("leaf")

	for range maxTraversalDepth {
		root = &traversalTestLink{next: root}
	}

	nodes, result := collectTraversal(root)

	want := traversalResult{
		nodes:        maxTraversalDepth,
		depthLimited: true,
	}

	if len(nodes) != maxTraversalDepth || result != want {
		t.Fatalf("result = %+v, want %+v", result, want)
	}
}

func TestTraversal_NodeLimit(t *testing.T) {
	children := make([]error, maxTraversalNodes)

	for i := range children {
		children[i] = errors.New("child")
	}

	root := &traversalTestMulti{
		children: children,
	}

	nodes, result := collectTraversal(root)

	want := traversalResult{
		nodes:       maxTraversalNodes,
		nodeLimited: true,
	}

	if len(nodes) != maxTraversalNodes || result != want {
		t.Fatalf("result = %+v, want %+v", result, want)
	}
}

func TestTraversal_NilChildren(t *testing.T) {
	child := errors.New("child")

	root := &traversalTestMulti{
		children: []error{nil, child, nil},
	}

	nodes, result := collectTraversal(root)

	requireCompleteTraversal(t, result, 2)

	if len(nodes) != 2 || nodes[1].branch != 1 {
		t.Fatal("original child index must be preserved")
	}
}

func TestTraversal_EdgeLimit(t *testing.T) {
	root := &traversalTestMulti{
		children: make([]error, maxTraversalEdges+1),
	}

	nodes, result := collectTraversal(root)

	want := traversalResult{
		nodes:       1,
		edgeLimited: true,
	}

	if len(nodes) != 1 || result != want {
		t.Fatalf("result = %+v, want %+v", result, want)
	}
}

func TestTraversal_EarlyStop(t *testing.T) {
	root := errors.Join(
		errors.New("first"),
		errors.New("second"),
	)

	result := walkErrorTree(root, func(node traversalNode) bool {
		return node.index == 0
	})

	want := traversalResult{
		nodes:   2,
		stopped: true,
	}

	if result != want {
		t.Fatalf("result = %+v, want %+v", result, want)
	}
}

func TestTraversal_Concurrent(t *testing.T) {
	root := errors.Join(
		fmt.Errorf("wrapped: %w", errors.New("left")),
		errors.New("right"),
	)

	var wg sync.WaitGroup

	for range 16 {
		wg.Go(func() {
			for range 32 {
				nodes, result := collectTraversal(root)

				if len(nodes) != 4 ||
					result != (traversalResult{nodes: 4}) {
					t.Errorf("unexpected traversal: %+v", result)
				}
			}
		})
	}

	wg.Wait()
}

func TestTraversal_ExactDepthLimit(t *testing.T) {
	root := errors.New("leaf")

	for range maxTraversalDepth - 1 {
		root = &traversalTestLink{next: root}
	}

	nodes, result := collectTraversal(root)

	requireCompleteTraversal(t, result, maxTraversalDepth)

	if len(nodes) != maxTraversalDepth {
		t.Fatalf("got %d nodes, want %d",
			len(nodes), maxTraversalDepth)
	}
}

func TestTraversal_ExactNodeLimit(t *testing.T) {
	children := make([]error, maxTraversalNodes-1)

	for i := range children {
		children[i] = errors.New("child")
	}

	root := &traversalTestMulti{
		children: children,
	}

	nodes, result := collectTraversal(root)

	requireCompleteTraversal(t, result, maxTraversalNodes)

	if len(nodes) != maxTraversalNodes {
		t.Fatalf("got %d nodes, want %d",
			len(nodes), maxTraversalNodes)
	}
}

func TestTraversal_ExactEdgeLimit(t *testing.T) {
	root := &traversalTestMulti{
		children: make([]error, maxTraversalEdges),
	}

	nodes, result := collectTraversal(root)

	requireCompleteTraversal(t, result, 1)

	if len(nodes) != 1 {
		t.Fatalf("got %d nodes, want 1", len(nodes))
	}
}

func TestTraversal_NonComparableCycle(t *testing.T) {
	children := make([]error, 1)

	root := traversalTestNonComparable{
		children: children,
	}

	children[0] = root

	nodes, result := collectTraversal(root)

	want := traversalResult{
		nodes:        maxTraversalDepth,
		depthLimited: true,
	}

	if len(nodes) != maxTraversalDepth || result != want {
		t.Fatalf("result = %+v, want %+v", result, want)
	}
}
