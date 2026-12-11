package dedup

import (
	"log/slog"
	"reflect"
	"testing"
)

func TestAttrs(t *testing.T) {
	input := []slog.Attr{
		slog.String("key", "first"),
		slog.Group("",
			slog.String("key", "second"),
			slog.Int("number", 42),
		),
		slog.Group("empty"),
	}

	want := []slog.Attr{
		slog.String("key", "first"),
		slog.Int("number", 42),
	}

	got := Attrs(input)

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	got[0] = slog.String("changed", "output")

	if input[0].String() != "key=first" {
		t.Fatal("result aliases input slice")
	}
}
