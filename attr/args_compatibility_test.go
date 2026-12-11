package attr

import (
	"log/slog"
	"reflect"
	"testing"
	"time"
)

func TestArgs_SlogCompatibility(t *testing.T) {
	tests := []struct {
		name string
		args []any
	}{
		{
			name: "empty",
		},
		{
			name: "mixed attributes and pairs",
			args: []any{
				slog.String("first", "a"),
				"second", 42,
				slog.Bool("third", true),
			},
		},
		{
			name: "attribute as pair value",
			args: []any{
				"nested", slog.String("key", "value"),
			},
		},
		{
			name: "consecutive malformed arguments",
			args: []any{42, true, nil},
		},
		{
			name: "malformed argument followed by valid pair",
			args: []any{42, "key", "value"},
		},
		{
			name: "trailing unpaired key",
			args: []any{"key", "value", "orphan"},
		},
		{
			name: "empty key",
			args: []any{"", "value"},
		},
		{
			name: "duplicate keys",
			args: []any{"key", "first", "key", "second"},
		},
		{
			name: "named group",
			args: []any{
				slog.Group("group", "key", "value"),
			},
		},
		{
			name: "unnamed group",
			args: []any{
				slog.Group("", "key", "value"),
			},
		},
		{
			name: "empty group",
			args: []any{slog.Group("empty")},
		},
		{
			name: "zero attribute",
			args: []any{slog.Attr{}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			record := slog.NewRecord(
				time.Time{},
				slog.LevelInfo,
				"test",
				0,
			)

			record.Add(tt.args...)

			var want []slog.Attr

			record.Attrs(func(a slog.Attr) bool {
				want = append(want, a)
				return true
			})

			got := Args(tt.args...)

			// slog.Record excludes directly empty groups.
			// Args currently preserves them, so normalize
			// through the same native record boundary.
			actual := slog.NewRecord(
				time.Time{},
				slog.LevelInfo,
				"test",
				0,
			)

			actual.AddAttrs(got...)

			var normalized []slog.Attr

			actual.Attrs(func(a slog.Attr) bool {
				normalized = append(normalized, a)
				return true
			})

			if len(normalized) != len(want) {
				t.Fatalf(
					"got %v, want %v",
					normalized, want,
				)
			}

			for i := range want {
				if !reflect.DeepEqual(normalized[i], want[i]) {
					t.Errorf(
						"attribute %d: got %v, want %v",
						i, normalized[i], want[i],
					)
				}
			}
		})
	}
}
