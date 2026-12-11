package attr

import "log/slog"

// Args converts mixed slog attributes and alternating key/value pairs into
// a slice of attributes using native slog argument-processing semantics.
// Malformed arguments are represented by an attribute with the key "!BADKEY"
// and the original argument as its value.
func Args(args ...any) []slog.Attr {
	attrs := make([]slog.Attr, 0, len(args)/2)

	for i := 0; i < len(args); {
		switch v := args[i].(type) {

		case slog.Attr:
			attrs = append(attrs, v)
			i++

		case string:
			if i+1 >= len(args) {
				attrs = append(attrs,
					slog.Any("!BADKEY", v),
				)
				i++
				continue
			}

			attrs = append(attrs,
				slog.Any(v, args[i+1]),
			)

			i += 2

		default:
			attrs = append(attrs,
				slog.Any("!BADKEY", v),
			)
			i++
		}
	}

	return attrs
}
