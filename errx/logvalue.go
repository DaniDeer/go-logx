package errx

import (
	"errors"
	"log/slog"
)

func (e *Error) LogValue() slog.Value {
	attrs := []slog.Attr{
		slog.String("message", e.Error()),
	}

	attrs = append(attrs, Attrs(e)...)

	if stack := innermostStack(e); len(stack) > 0 {
		attrs = append(attrs,
			slog.Attr{
				Key:   "stack_trace",
				Value: slog.AnyValue(stackAttrs(stack)),
			},
		)
	}

	attrs = appendCause(attrs, e.err)

	return slog.GroupValue(attrs...)
}

// innermostStack walks the error chain and returns the frames from the deepest
// stackProvider that has them. This is the most useful stack — closest to the error origin.
func innermostStack(err error) []StackFrame {
	var deepest []StackFrame

	for err != nil {
		if sp, ok := err.(stackProvider); ok {
			if frames := sp.StackFrames(); len(frames) > 0 {
				deepest = frames
			}
		}
		err = errors.Unwrap(err)
	}

	return deepest
}

// compact serializes the error without a stack trace. Used for cause chain entries
// to keep log output concise — only the outermost error includes a stack trace.
func (e *Error) compact() slog.Value {
	attrs := []slog.Attr{
		slog.String("message", e.Error()),
	}

	attrs = append(attrs, Attrs(e)...)

	attrs = appendCause(attrs, e.err)

	return slog.GroupValue(attrs...)
}

// appendCause serializes the immediate wrapped cause without skipping error
// chain entries or adding nested stack traces.
func appendCause(attrs []slog.Attr, err error) []slog.Attr {
	cause := errors.Unwrap(err)
	if cause == nil {
		return attrs
	}

	//nolint:errorlint // Inspect only the immediate cause to preserve chain structure.
	if ce, ok := cause.(*Error); ok {
		return append(attrs, slog.Attr{Key: "cause", Value: ce.compact()})
	}

	return append(attrs, slog.String("cause", cause.Error()))
}
