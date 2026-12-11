package attr

import (
	"fmt"
	"log/slog"
	"testing"
)

func BenchmarkMerge(b *testing.B) {
	b.Run("Empty", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			_ = Merge()
		}
	})

	b.Run("SingleGroup", func(b *testing.B) {
		group := []slog.Attr{
			slog.String("service", "gateway"),
			slog.String("runtime", "host"),
			slog.Int("version", 1),
		}

		b.ReportAllocs()

		for b.Loop() {
			_ = Merge(group)
		}
	})

	b.Run("DisjointGroups", func(b *testing.B) {
		first := []slog.Attr{
			slog.String("service", "gateway"),
			slog.String("runtime", "host"),
		}

		second := []slog.Attr{
			slog.String("operation", "connect"),
			slog.Int("attempt", 1),
		}

		b.ReportAllocs()

		for b.Loop() {
			_ = Merge(first, second)
		}
	})

	b.Run("OverlappingGroups", func(b *testing.B) {
		first := []slog.Attr{
			slog.String("service", "gateway"),
			slog.String("operation", "connect"),
			slog.Int("attempt", 1),
		}

		second := []slog.Attr{
			slog.String("operation", "dial"),
			slog.Int("attempt", 2),
			slog.String("protocol", "tcp"),
		}

		b.ReportAllocs()

		for b.Loop() {
			_ = Merge(first, second)
		}
	})

	b.Run("InlineGroups", func(b *testing.B) {
		first := []slog.Attr{
			slog.String("service", "gateway"),
			slog.Group("",
				slog.String("operation", "connect"),
				slog.Int("attempt", 1),
			),
		}

		second := []slog.Attr{
			slog.Group("",
				slog.String("operation", "dial"),
				slog.String("protocol", "tcp"),
			),
		}

		b.ReportAllocs()

		for b.Loop() {
			_ = Merge(first, second)
		}
	})

	b.Run("MultipleErrorLayers", func(b *testing.B) {
		groups := make([][]slog.Attr, 8)

		for i := range groups {
			groups[i] = []slog.Attr{
				slog.String("operation", "connect"),
				slog.Int("attempt", i),
				slog.String(
					fmt.Sprintf("layer_%d", i),
					"value",
				),
			}
		}

		b.ReportAllocs()

		for b.Loop() {
			_ = Merge(groups...)
		}
	})
}
