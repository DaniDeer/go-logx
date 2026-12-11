package errx

import "log/slog"

// LogValue returns the structured diagnostic representation
// of the error using bounded traversal and diagnostic capture.
//
// Attributes are selected from shared linear contexts. Independent
// branches retain separate diagnostic contexts and stack information.
//
// These bounds do not restrict arbitrary computation performed by
// external error providers or attribute values.
func (e *Error) LogValue() slog.Value {
	return renderErrorTree(e)
}
