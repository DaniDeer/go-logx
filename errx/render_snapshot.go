package errx

// renderNode describes a visited error and its child relationships
// within a single bounded rendering snapshot.
type renderNode struct {
	traversalNode
	children []int
}

// renderSnapshot owns the bounded structural representation used
// by one rendering operation.
//
// Error objects remain externally owned. Building the snapshot
// does not evaluate messages, attributes, stacks, or LogValuers.
type renderSnapshot struct {
	nodes  []renderNode
	result traversalResult
}

// buildRenderSnapshot traverses the error tree once and records
// the visited nodes and their relationships.
//
// All branches share the traversal depth, node, and edge budgets.
func buildRenderSnapshot(root error) renderSnapshot {
	var snapshot renderSnapshot

	snapshot.result = walkErrorTree(
		root,
		func(node traversalNode) bool {
			snapshot.nodes = append(
				snapshot.nodes,
				renderNode{
					traversalNode: node,
				},
			)

			if node.parent >= 0 {
				parent := &snapshot.nodes[node.parent]

				parent.children = append(
					parent.children,
					node.index,
				)
			}

			return true
		},
	)

	return snapshot
}

// incomplete reports whether traversal omitted part of the tree
// because of a cycle or an exhausted traversal budget.
func (s renderSnapshot) incomplete() bool {
	return s.result.cycles > 0 ||
		s.result.depthLimited ||
		s.result.nodeLimited ||
		s.result.edgeLimited ||
		s.result.stopped
}
