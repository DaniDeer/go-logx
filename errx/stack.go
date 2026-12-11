package errx

// StackTrace returns the same defensive frame copy as StackFrames.
func (e *Error) StackTrace() []StackFrame {
	return e.StackFrames()
}

func stackAttrs(stack []StackFrame) any {
	out := make([]map[string]any, 0, len(stack))

	for _, frame := range stack {
		out = append(out, map[string]any{
			"function": frame.Function,
			"file":     frame.File,
			"line":     frame.Line,
		})
	}

	return out
}

// selectStack selects the deepest normalizable stack from the
// shared linear error context.
//
// Stack presence is preserved even if no provider can be normalized.
// Independent child branches are deliberately excluded.
func selectStack(err error) stackInspection {
	var selected stackInspection

	walkErrorTree(err, func(node traversalNode) bool {
		current := inspectStack(node.err)

		if current.present {
			selected.present = true
		}

		if len(current.frames) > 0 {
			selected.frames = current.frames
		}

		return !node.multi
	})

	return selected
}
