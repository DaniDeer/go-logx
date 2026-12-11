package errx

import "reflect"

const (
	maxTraversalDepth = 64
	maxTraversalNodes = 256
	maxTraversalEdges = 256
)

// traversalNode describes an error and its position in the tree.
// The root has depth zero, parent -1 and branch -1.
type traversalNode struct {
	err    error
	index  int
	parent int
	depth  int
	branch int
	multi  bool
}

// traversalResult reports the outcome of a bounded traversal.
type traversalResult struct {
	nodes        int
	cycles       int
	depthLimited bool
	nodeLimited  bool
	edgeLimited  bool
	stopped      bool
}

type traversalState struct {
	result traversalResult
	edges  int
	path   map[error]struct{}
	visit  func(traversalNode) bool
}

// walkErrorTree visits errors in deterministic pre-order depth-first order.
//
// Returning false from visit stops the traversal.
//
// Cycle detection is path-local. Shared children in independent
// branches are visited independently.
//
// Non-comparable errors remain protected by traversal budgets.
func walkErrorTree(
	root error,
	visit func(traversalNode) bool,
) traversalResult {
	if root == nil {
		return traversalResult{}
	}

	state := traversalState{
		path:  make(map[error]struct{}),
		visit: visit,
	}

	state.walk(root, 0, -1, -1)

	return state.result
}

func (s *traversalState) walk(
	err error,
	depth int,
	parent int,
	branch int,
) {
	if err == nil || s.result.stopped {
		return
	}

	if depth >= maxTraversalDepth {
		s.result.depthLimited = true
		return
	}

	if s.result.nodes >= maxTraversalNodes {
		s.result.nodeLimited = true
		return
	}

	// Comparable checks the actual value, including any
	// dynamically typed values stored in interface fields.
	if reflect.ValueOf(err).Comparable() {
		if _, exists := s.path[err]; exists {
			s.result.cycles++
			return
		}

		s.path[err] = struct{}{}
		defer delete(s.path, err)
	}

	_, multi := err.(interface {
		Unwrap() []error
	})

	index := s.result.nodes
	s.result.nodes++

	node := traversalNode{
		err:    err,
		index:  index,
		parent: parent,
		depth:  depth,
		branch: branch,
		multi:  multi,
	}

	if !s.visit(node) {
		s.result.stopped = true
		return
	}

	// Typed-nil errors retain their structural position but
	// are terminal nodes. Do not invoke methods on nil receivers.
	if isNilStackValue(reflect.ValueOf(err)) {
		return
	}

	//nolint:errorlint // Inspect only the current node to preserve bounded traversal.
	switch wrapped := err.(type) {
	case *MultiError:
		if wrapped != nil {
			s.walkChildren(wrapped.errs, depth, index)
		}

	case interface{ Unwrap() []error }:
		s.walkChildren(wrapped.Unwrap(), depth, index)

	case interface{ Unwrap() error }:
		if !s.canFollowEdge() {
			return
		}

		s.walk(wrapped.Unwrap(), depth+1, index, -1)
	}
}

// walkChildren visits multi-error children within the shared
// edge budget. Own MultiError values can supply their immutable
// internal slice without allocating a defensive public copy.
func (s *traversalState) walkChildren(
	children []error,
	depth int,
	parent int,
) {
	for i, child := range children {
		if !s.canFollowEdge() {
			return
		}

		s.walk(child, depth+1, parent, i)
	}
}

// canFollowEdge bounds child inspection independently of node
// count. This also limits work for malformed external errors
// containing large numbers of nil children.
func (s *traversalState) canFollowEdge() bool {
	if s.result.stopped {
		return false
	}

	if s.edges >= maxTraversalEdges {
		s.result.edgeLimited = true
		return false
	}

	s.edges++

	return true
}
