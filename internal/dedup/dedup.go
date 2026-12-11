package dedup

import "log/slog"

// Attrs removes duplicate attribute keys while preserving their order.
// The first occurrence of a key wins.
//
// Unnamed groups are transparent and their attributes participate in
// deduplication at the current level. Empty groups are ignored.
// Named, non-empty groups are treated as atomic attributes.
//
// The input slice is not modified. The returned outer slice is independent,
// but nested attribute values are not copied.
func Attrs(attrs []slog.Attr) []slog.Attr {
	return Merge(attrs)
}

// Merge applies the Attrs contract across multiple input slices
// without constructing an intermediate combined slice.
func Merge(groups ...[]slog.Attr) []slog.Attr {
	var size int

	for _, group := range groups {
		size += len(group)
	}

	seen := make(map[string]struct{})
	out := make([]slog.Attr, 0, size)

	for _, group := range groups {
		out = appendUnique(out, group, seen)
	}

	return out
}

func appendUnique(
	out []slog.Attr,
	attrs []slog.Attr,
	seen map[string]struct{},
) []slog.Attr {
	for _, a := range attrs {
		if a.Value.Kind() == slog.KindGroup {
			children := a.Value.Group()

			if len(children) == 0 {
				continue
			}

			if a.Key == "" {
				out = appendUnique(out, children, seen)
				continue
			}
		}

		if _, ok := seen[a.Key]; ok {
			continue
		}

		seen[a.Key] = struct{}{}
		out = append(out, a)
	}

	return out
}
