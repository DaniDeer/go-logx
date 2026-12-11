package errx

import (
	"log/slog"

	"github.com/DaniDeer/go-logx/attr"
)

// renderContext contains the diagnostic context selected from
// a captured linear error chain.
type renderContext struct {
	attrs []slog.Attr
	stack stackInspection
}

// selectRenderContext selects attributes and stack information
// exclusively from captured snapshot diagnostics.
//
// Native linear edges are used so that diagnostic omission of
// technical wrappers cannot accidentally discard context.
//
// The first multi-error node belongs to the shared context,
// but its independent child branches do not.
func selectRenderContext(
	snapshot renderSnapshot,
	evaluation renderEvaluation,
	index int,
) renderContext {
	var context renderContext
	var groups [][]slog.Attr

	for index >= 0 && index < len(snapshot.nodes) {
		node := snapshot.nodes[index]
		diagnostic := evaluation.nodes[index]

		if len(diagnostic.attrs) > 0 {
			groups = append(groups, diagnostic.attrs)
		}

		if diagnostic.stack.present {
			context.stack.present = true
		}

		if len(diagnostic.stack.frames) > 0 {
			context.stack.frames = diagnostic.stack.frames
		}

		if node.multi {
			break
		}

		index = snapshot.linearChild(index)
	}

	context.attrs = attr.Merge(groups...)

	return context
}

// isReservedRenderKey reports whether a top-level attribute
// name belongs to the structured error representation.
func isReservedRenderKey(key string) bool {
	switch key {
	case "message",
		"cause",
		"stack_trace",
		"stack_status",
		"_errx":
		return true

	default:
		return false
	}
}

// renderUserAttrs excludes reserved diagnostic keys from the
// rendered error group without modifying the original attrs.
//
// Named user groups remain opaque. Reserved names inside
// those groups are not reserved at the error-group level.
//
// Unnamed groups have already been merged by attr.Merge.
func renderUserAttrs(attrs []slog.Attr) []slog.Attr {
	var filtered []slog.Attr

	for _, a := range attrs {
		if !isReservedRenderKey(a.Key) {
			filtered = append(filtered, a)
		}
	}

	return filtered
}
