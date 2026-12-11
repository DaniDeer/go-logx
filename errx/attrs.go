package errx

import (
	"log/slog"

	"github.com/DaniDeer/go-logx/attr"
)

type attrError interface {
	Attrs() []slog.Attr
}

// Attrs extracts attributes from the shared linear error context.
//
// Outer attributes take precedence over inner attributes with the
// same key. At a multi-error boundary, the node's own attributes
// are included, but its independent child branches are not merged.
//
// Traversal is bounded and does not modify the underlying errors.
// The returned slice is independent of the source attribute slices;
// arbitrary nested values are not deeply copied.
//
// Direct extraction does not apply the structured renderer's
// reserved-key filtering or attribute capture budgets.
func Attrs(err error) []slog.Attr {
	var groups [][]slog.Attr

	walkErrorTree(err, func(node traversalNode) bool {
		if ae, ok := node.err.(attrError); ok {
			groups = append(groups, ae.Attrs())
		}

		// Independent branches must retain their own context.
		return !node.multi
	})

	return attr.Merge(groups...)
}
