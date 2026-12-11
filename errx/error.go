package errx

import (
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"slices"

	"github.com/DaniDeer/go-logx/attr"
)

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

type Error struct {
	err    error
	attrs  []slog.Attr
	stack  []StackFrame
	origin errorOrigin
}

func New(msg string, args ...any) error {
	return &Error{
		err:    errors.New(msg),
		attrs:  attr.Args(args...),
		stack:  callers(3),
		origin: originNew,
	}
}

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

func (e *Error) Error() string {
	return e.err.Error()
}

func (e *Error) Unwrap() error {
	return e.err
}

func (e *Error) Attrs() []slog.Attr {
	return slices.Clone(e.attrs)
}

// StackFrames returns the stack frames captured for this error.
// It satisfies the stackProvider interface.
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
