package errx

import (
	"log/slog"
	"slices"
	"strings"
)

// MultiError holds an ordered list of non-nil errors collected from a batch
// operation or multi-field validation.
//
// It implements error, slog.LogValuer, and Unwrap() []error.
// Nested multi-error structures retain their identity and order.
type MultiError struct {
	errs []error
}

// Join collects non-nil errors into a single MultiError.
// It preserves child identity, order, and nested aggregate structure.
// Returns nil if every input is nil, so callers can do:
//
//	if joined := errx.Join(errs...); joined != nil { ... }
func Join(errs ...error) error {
	var nonNil []error
	for _, err := range errs {
		if err != nil {
			nonNil = append(nonNil, err)
		}
	}
	if len(nonNil) == 0 {
		return nil
	}
	return &MultiError{errs: nonNil}
}

// Error returns all child messages joined by "; ".
func (m *MultiError) Error() string {
	msgs := make([]string, len(m.errs))
	for i, err := range m.errs {
		msgs[i] = err.Error()
	}
	return strings.Join(msgs, "; ")
}

// Unwrap returns a defensive copy of the child error slice so that
// errors.Is and errors.As can traverse the underlying errors.
func (m *MultiError) Unwrap() []error {
	return slices.Clone(m.errs)
}

// LogValue returns a bounded, branch-aware diagnostic representation.
// Captured children retain their numeric branch indices and independent contexts.
// Plain leaf errors without structured context render as message strings.
//
// Rendering does not delegate to arbitrary external LogValuer or JSON
// marshaler implementations for error-tree nodes.
func (m *MultiError) LogValue() slog.Value {
	return renderErrorTree(m)
}
