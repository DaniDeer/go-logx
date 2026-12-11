package errx

import (
	"log/slog"
	"reflect"
	"strings"
	"unicode/utf8"
)

const (
	maxRenderMessageBytes = 4096
	maxRenderNodeAttrs    = 64
	maxRenderTotalAttrs   = 1024
	maxRenderAttrDepth    = 16

	renderUnavailableMessage = "[error context unavailable]"
	renderTypedNilMessage    = "[typed nil error]"
)

// renderDiagnostic contains the bounded, node-local diagnostic
// information associated with one captured snapshot node.
type renderDiagnostic struct {
	message string
	attrs   []slog.Attr
	stack   stackInspection
}

// renderEvaluation owns diagnostic data for one rendering operation.
// Entries use the same indices as the structural snapshot.
type renderEvaluation struct {
	nodes          []renderDiagnostic
	messageLimited bool
	attrLimited    bool
}

// evaluateRenderSnapshot evaluates captured nodes without following
// additional native error edges.
//
// Messages are evaluated bottom-up. Attributes and stacks are
// evaluated in snapshot order to preserve outermost precedence
// when the shared attribute budget is exhausted.
func evaluateRenderSnapshot(
	snapshot renderSnapshot,
) renderEvaluation {
	evaluation := renderEvaluation{
		nodes: make([]renderDiagnostic, len(snapshot.nodes)),
	}

	for i := len(snapshot.nodes) - 1; i >= 0; i-- {
		message := evaluation.evaluateMessage(snapshot, i)
		evaluation.nodes[i].message = evaluation.limitMessage(message)
	}

	remainingAttrs := maxRenderTotalAttrs

	for i, node := range snapshot.nodes {
		evaluation.nodes[i].attrs = evaluation.captureAttrs(
			node.err,
			&remainingAttrs,
		)

		evaluation.nodes[i].stack = captureRenderStack(node.err)
	}

	return evaluation
}

// evaluateMessage avoids recursively evaluating the Error methods
// of our own structured error types.
func (e *renderEvaluation) evaluateMessage(
	snapshot renderSnapshot,
	index int,
) string {
	node := snapshot.nodes[index]

	if isNilStackValue(reflect.ValueOf(node.err)) {
		return renderTypedNilMessage
	}

	//nolint:errorlint // Evaluate only the captured node.
	switch node.err.(type) {
	case *Error:
		child := snapshot.linearChild(index)

		if child == noRenderNode {
			return renderUnavailableMessage
		}

		// New delegates to its message leaf.
		// Wrap delegates to its cached fmt.Errorf message.
		// With delegates to the original error.
		//
		// In all cases the captured native child has already
		// been evaluated without additional traversal.
		return e.nodes[child].message

	case *MultiError:
		return e.aggregateMessage(node.children, "; ")
	}

	if node.multi {
		// Do not invoke an external aggregate's potentially
		// recursive Error method over uncaptured branches.
		return e.aggregateMessage(node.children, "\n")
	}

	// External leaf and linear wrapper methods are a trust
	// boundary. Their internal work cannot be bounded here.
	return node.err.Error()
}

// aggregateMessage combines only captured child messages.
// The builder never grows beyond the per-message byte budget.
func (e *renderEvaluation) aggregateMessage(
	children []int,
	separator string,
) string {
	var builder strings.Builder

	for i, child := range children {
		if i > 0 {
			if !e.appendMessagePart(&builder, separator) {
				break
			}
		}

		if !e.appendMessagePart(
			&builder,
			e.nodes[child].message,
		) {
			break
		}
	}

	return builder.String()
}

func (e *renderEvaluation) appendMessagePart(
	builder *strings.Builder,
	part string,
) bool {
	remaining := maxRenderMessageBytes - builder.Len()

	if len(part) <= remaining {
		builder.WriteString(part)
		return true
	}

	e.messageLimited = true

	builder.WriteString(
		renderStringPrefix(part, remaining),
	)

	return false
}

// limitMessage bounds retained message data.
func (e *renderEvaluation) limitMessage(message string) string {
	if len(message) <= maxRenderMessageBytes {
		return message
	}

	e.messageLimited = true

	// Clone the retained prefix so a small diagnostic message
	// does not retain an arbitrarily large backing string.
	return strings.Clone(
		renderStringPrefix(message, maxRenderMessageBytes),
	)
}

// renderStringPrefix avoids splitting a valid UTF-8 rune at the
// truncation boundary.
func renderStringPrefix(value string, limit int) string {
	if limit <= 0 {
		return ""
	}

	if len(value) <= limit {
		return value
	}

	for limit > 0 && !utf8.RuneStart(value[limit]) {
		limit--
	}

	return value[:limit]
}

// captureAttrs retains only bounded node-local attributes.
// It does not merge groups or resolve LogValuer values.
func (e *renderEvaluation) captureAttrs(
	err error,
	remaining *int,
) []slog.Attr {
	if err == nil || isNilStackValue(reflect.ValueOf(err)) {
		return nil
	}

	var attrs []slog.Attr

	//nolint:errorlint // Access only the current structured error.
	if structured, ok := err.(*Error); ok {
		attrs = structured.attrs
	} else if provider, ok := err.(attrError); ok {
		attrs = provider.Attrs()
	}

	local := maxRenderNodeAttrs

	return e.captureAttrGroup(
		attrs,
		0,
		&local,
		remaining,
	)
}

// captureAttrGroup captures attribute nodes within shared local
// and global budgets, including nested named and unnamed groups.
//
// Group slices are independently owned. Arbitrary scalar values,
// Any values, and LogValuers are not resolved or deeply copied.
func (e *renderEvaluation) captureAttrGroup(
	attrs []slog.Attr,
	depth int,
	local *int,
	remaining *int,
) []slog.Attr {
	var captured []slog.Attr

	capacity := min(len(attrs), *local, *remaining)
	if capacity > 0 {
		captured = make([]slog.Attr, 0, capacity)
	}

	for _, a := range attrs {
		if *local == 0 || *remaining == 0 {
			e.attrLimited = true
			break
		}

		*local -= 1
		*remaining -= 1

		if a.Value.Kind() == slog.KindGroup {
			children := a.Value.Group()

			if len(children) > 0 &&
				depth >= maxRenderAttrDepth {
				e.attrLimited = true
				continue
			}

			a.Value = slog.GroupValue(
				e.captureAttrGroup(
					children,
					depth+1,
					local,
					remaining,
				)...,
			)
		}

		captured = append(captured, a)
	}

	return captured
}

// captureRenderStack avoids unnecessary public accessor copies
// for our own structured errors.
func captureRenderStack(err error) stackInspection {
	//nolint:errorlint // Access only the current structured error.
	if structured, ok := err.(*Error); ok {
		if structured == nil || len(structured.stack) == 0 {
			return stackInspection{}
		}

		return stackInspection{
			present: true,
			frames:  cloneBoundedFrames(structured.stack),
		}
	}

	return inspectStack(err)
}
