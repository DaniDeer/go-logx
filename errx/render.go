package errx

import (
	"log/slog"
	"reflect"
	"strconv"
)

// renderErrorTree prepares the structured representation using
// one bounded snapshot and one diagnostic evaluation.
func renderErrorTree(root error) slog.Value {
	snapshot := buildRenderSnapshot(root)

	if len(snapshot.nodes) == 0 {
		return slog.GroupValue()
	}

	evaluation := evaluateRenderSnapshot(snapshot)

	value := renderNodeValue(
		snapshot,
		evaluation,
		0,
		true,
	)

	diagnostics := renderDiagnostics(snapshot, evaluation)

	if len(diagnostics) == 0 {
		return value
	}

	if value.Kind() != slog.KindGroup {
		value = slog.GroupValue(
			slog.String("message", evaluation.nodes[0].message),
		)
	}

	attrs := append(
		value.Group(),
		slog.Attr{
			Key:   "_errx",
			Value: slog.GroupValue(diagnostics...),
		},
	)

	return slog.GroupValue(attrs...)
}

// renderNodeValue renders only captured snapshot nodes.
//
// includeStack marks the beginning of an independent linear
// diagnostic context.
func renderNodeValue(
	snapshot renderSnapshot,
	evaluation renderEvaluation,
	index int,
	includeStack bool,
) slog.Value {
	node := snapshot.nodes[index]
	diagnostic := evaluation.nodes[index]

	if isNilStackValue(reflect.ValueOf(node.err)) {
		return slog.GroupValue(
			slog.String("message", diagnostic.message),
		)
	}

	if node.multi {
		return renderMultiNode(
			snapshot,
			evaluation,
			index,
			includeStack,
		)
	}

	context := selectRenderContext(
		snapshot,
		evaluation,
		index,
	)

	cause := snapshot.diagnosticCause(index)

	if isPlainRenderNode(node, context, cause) {
		return slog.StringValue(diagnostic.message)
	}

	capacity := 1 + len(context.attrs)

	if includeStack && context.stack.present {
		capacity++
	}

	if cause != noRenderNode {
		capacity++
	}

	attrs := make([]slog.Attr, 0, capacity)

	attrs = append(
		attrs,
		slog.String("message", diagnostic.message),
	)

	attrs = appendRenderUserAttrs(attrs, context.attrs)

	if includeStack {
		attrs = appendRenderStack(attrs, context.stack)
	}

	if cause != noRenderNode {
		attrs = append(
			attrs,
			slog.Attr{
				Key: "cause",
				Value: renderNodeValue(
					snapshot,
					evaluation,
					cause,
					false,
				),
			},
		)
	}

	return slog.GroupValue(attrs...)
}

// isPlainRenderNode identifies leaf errors that do not require
// structured diagnostic output.
func isPlainRenderNode(
	node renderNode,
	context renderContext,
	cause int,
) bool {
	//nolint:errorlint // Inspect only the current snapshot node.
	if _, ok := node.err.(*Error); ok {
		return false
	}

	if _, ok := node.err.(slog.LogValuer); ok {
		return false
	}

	if _, ok := node.err.(interface{ Unwrap() error }); ok {
		return false
	}

	return cause == noRenderNode &&
		len(context.attrs) == 0 &&
		!context.stack.present
}

// renderMultiNode preserves the original numeric branch indices
// and renders independent children within the existing snapshot.
func renderMultiNode(
	snapshot renderSnapshot,
	evaluation renderEvaluation,
	index int,
	includeStack bool,
) slog.Value {
	node := snapshot.nodes[index]

	attrs := make(
		[]slog.Attr,
		0,
		len(node.children),
	)

	// A foreign aggregate may carry its own diagnostic context.
	// Keep its user attributes separate from numeric child keys.
	if includeStack {
		context := selectRenderContext(
			snapshot,
			evaluation,
			index,
		)

		if len(context.attrs) > 0 {
			userAttrs := appendRenderUserAttrs(
				make([]slog.Attr, 0, len(context.attrs)),
				context.attrs,
			)

			if len(userAttrs) > 0 {
				attrs = append(attrs, slog.Attr{
					Key:   "attrs",
					Value: slog.GroupValue(userAttrs...),
				})
			}
		}

		attrs = appendRenderStack(attrs, context.stack)
	}

	for _, child := range node.children {
		attrs = append(
			attrs,
			slog.Attr{
				Key: strconv.Itoa(
					snapshot.nodes[child].branch,
				),
				Value: renderNodeValue(
					snapshot,
					evaluation,
					child,
					true,
				),
			},
		)
	}

	if len(attrs) == 0 {
		// Avoid silently dropping an empty diagnostic group.
		attrs = append(
			attrs,
			slog.String(
				"message",
				evaluation.nodes[index].message,
			),
		)
	}

	return slog.GroupValue(attrs...)
}

// appendRenderStack emits at most one selected stack for the
// current linear diagnostic context.
func appendRenderStack(
	attrs []slog.Attr,
	stack stackInspection,
) []slog.Attr {
	if len(stack.frames) > 0 {
		return append(
			attrs,
			slog.Any(
				"stack_trace",
				stackAttrs(stack.frames),
			),
		)
	}

	if stack.present {
		return append(
			attrs,
			slog.String("stack_status", "unsupported"),
		)
	}

	return attrs
}

// renderDiagnostics exposes incomplete rendering without
// changing the output of ordinary complete error trees.
func renderDiagnostics(
	snapshot renderSnapshot,
	evaluation renderEvaluation,
) []slog.Attr {
	if !snapshot.incomplete() &&
		!evaluation.messageLimited &&
		!evaluation.attrLimited {
		return nil
	}

	return []slog.Attr{
		slog.Bool("truncated", true),
		slog.Bool("depth_limited", snapshot.result.depthLimited),
		slog.Bool("node_limited", snapshot.result.nodeLimited),
		slog.Bool("edge_limited", snapshot.result.edgeLimited),
		slog.Int("cycles", snapshot.result.cycles),
		slog.Bool("stopped", snapshot.result.stopped),
		slog.Bool("message_limited", evaluation.messageLimited),
		slog.Bool("attribute_limited", evaluation.attrLimited),
	}
}
