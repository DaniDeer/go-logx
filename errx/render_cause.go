package errx

const noRenderNode = -1

// linearChild returns the captured native child of a linear
// error node. It never follows an error outside the snapshot.
func (s renderSnapshot) linearChild(index int) int {
	if index < 0 || index >= len(s.nodes) {
		return noRenderNode
	}

	node := s.nodes[index]

	if node.multi || len(node.children) != 1 {
		return noRenderNode
	}

	return node.children[0]
}

// diagnosticCause returns the diagnostic successor of a node.
//
// Constructor metadata allows technical implementation details
// to be omitted without altering the native error chain.
func (s renderSnapshot) diagnosticCause(index int) int {
	if index < 0 || index >= len(s.nodes) {
		return noRenderNode
	}

	node := s.nodes[index]

	//nolint:errorlint // Inspect only the captured node, never traverse through errors.As.
	structured, ok := node.err.(*Error)

	if !ok || structured == nil {
		return s.linearChild(index)
	}

	switch structured.origin {
	case originNew:
		// New stores its message in a native leaf error.
		// That leaf is not a separate diagnostic cause.
		return noRenderNode

	case originWrap:
		// Wrap creates an internal fmt.Errorf wrapper.
		// Its captured child is the original wrapped error.
		return s.linearChild(s.linearChild(index))

	case originWith, originUnknown:
		return s.linearChild(index)

	default:
		return s.linearChild(index)
	}
}
