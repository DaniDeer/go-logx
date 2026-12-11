package attr

import (
	"log/slog"

	"github.com/DaniDeer/go-logx/internal/dedup"
)

// Merge combines attribute slices in input order.
// The first occurrence of a key wins.
//
// Unnamed groups are processed inline at the current level.
// Empty groups are ignored. Named, non-empty groups are treated as atomic
// attributes and are not recursively merged.
//
// Input slices are not modified. The returned outer slice is independent;
// nested values are not deeply copied or resolved.
func Merge(groups ...[]slog.Attr) []slog.Attr {
	return dedup.Merge(groups...)
}
