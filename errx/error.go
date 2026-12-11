package errx

import (
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"slices"

	"github.com/DaniDeer/go-logx/attr"
)

// StackFrame describes a diagnostic source location.
// File and Function may contain sensitive build or filesystem details.
type StackFrame struct {
	Function string `json:"function"`
	File     string `json:"file"`
	Line     int    `json:"line"`
}

// errorOrigin records how an Error was constructed so that
// diagnostic rendering can distinguish creation, wrapping,
// and enrichment without changing native error semantics.
type errorOrigin uint8

const (
	originUnknown errorOrigin = iota
	originNew
	originWrap
	originWith
)

// Error wraps an underlying Go error with structured diagnostic context.
// Its LogValue method provides bounded, branch-aware rendering.
type Error struct {
	err    error
	attrs  []slog.Attr
	stack  []StackFrame
	origin errorOrigin
}

// New creates a structured error with a message, attributes, and
// captured stack information.
//
// Arguments follow the attribute conventions of attr.Args.
func New(msg string, args ...any) error {
	return &Error{
		err:    errors.New(msg),
		attrs:  attr.Args(args...),
		stack:  callers(3),
		origin: originNew,
	}
}

// Wrap adds message context and attributes while preserving the
// underlying error for native Go error inspection.
//
// Wrap returns nil if err is nil. A stack is captured only when
// no existing stack is detected in the inspected shared linear context.
func Wrap(err error, msg string, args ...any) error {
	if err == nil {
		return nil
	}

	var stack []StackFrame
	if !hasStack(err) {
		stack = callers(3)
	}

	return &Error{
		err:    fmt.Errorf("%s: %w", msg, err),
		attrs:  attr.Args(args...),
		stack:  stack,
		origin: originWrap,
	}
}

// With adds attributes without changing the underlying error message.
//
// With returns nil if err is nil. It uses the same stack capture
// policy as Wrap and does not modify the original error.
func With(err error, args ...any) error {
	if err == nil {
		return nil
	}

	var stack []StackFrame
	if !hasStack(err) {
		stack = callers(3)
	}

	return &Error{
		err:    err,
		attrs:  attr.Args(args...),
		stack:  stack,
		origin: originWith,
	}
}

// stackProvider is implemented by errors that carry normalized stack frames.
// *errx.Error satisfies this natively. External error types may implement
// StackFrames() []StackFrame to integrate fully with errx's display logic.
type stackProvider interface {
	StackFrames() []StackFrame
}

// stackTracer is a generic interface for external errors that carry a stack trace
// and can express it as an untyped value. Errors that implement StackTrace() any
// satisfy this interface and are detected before the reflect fallback.
// Note: pkg/errors errors do NOT satisfy this — their StackTrace() returns a
// concrete type, not any. Those are handled by the reflect fallback.
type stackTracer interface {
	StackTrace() any
}

// hasStack reports whether the shared linear error context
// already carries a stack, including an unsupported external stack.
//
// Independent child branches do not suppress stack capture for
// their enclosing shared context.
func hasStack(err error) bool {
	found := false

	walkErrorTree(err, func(node traversalNode) bool {
		if inspectStack(node.err).present {
			found = true
			return false
		}

		return !node.multi
	})

	return found
}

// Error returns the underlying error message.
func (e *Error) Error() string {
	return e.err.Error()
}

// Unwrap returns the underlying error for native Go error inspection.
func (e *Error) Unwrap() error {
	return e.err
}

// Attrs returns a defensive copy of this error's own attribute slice.
// Mutable values stored within attributes are not deeply copied.
func (e *Error) Attrs() []slog.Attr {
	return slices.Clone(e.attrs)
}

// StackFrames returns a defensive copy of the stack frames
// captured for this error, rather than a stack selected from its causes.
func (e *Error) StackFrames() []StackFrame {
	return slices.Clone(e.stack)
}

func callers(skip int) []StackFrame {
	pcs := make([]uintptr, 32)

	n := runtime.Callers(skip, pcs)

	frames := runtime.CallersFrames(pcs[:n])

	var out []StackFrame

	for {
		frame, more := frames.Next()

		out = append(out, StackFrame{
			Function: frame.Function,
			File:     frame.File,
			Line:     frame.Line,
		})

		if !more {
			break
		}
	}

	return out
}
