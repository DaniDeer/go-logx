package errx

import "log/slog"

// LogValue returns the structured diagnostic representation
// of the error using a bounded rendering operation.
func (e *Error) LogValue() slog.Value {
	return renderErrorTree(e)
}
