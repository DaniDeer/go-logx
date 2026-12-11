package attr

import (
	"log/slog"
	"reflect"
	"testing"
)

func TestMerge_Contracts(t *testing.T) {
	tests := []struct {
		name   string
		groups [][]slog.Attr
		want   []slog.Attr
	}{
		{
			name: "duplicate keys within one slice",
			groups: [][]slog.Attr{
				{
					slog.String("key", "first"),
					slog.String("key", "second"),
				},
			},
			want: []slog.Attr{
				slog.String("key", "first"),
			},
		},
		{
			name: "named groups are atomic",
			groups: [][]slog.Attr{
				{slog.Group("request", "method", "GET")},
				{slog.Group("request", "status", 200)},
			},
			want: []slog.Attr{
				slog.Group("request", "method", "GET"),
			},
		},
		{
			name: "scalar wins against named group",
			groups: [][]slog.Attr{
				{slog.String("request", "first")},
				{slog.Group("request", "method", "GET")},
			},
			want: []slog.Attr{
				slog.String("request", "first"),
			},
		},
		{
			name: "named group wins against scalar",
			groups: [][]slog.Attr{
				{slog.Group("request", "method", "GET")},
				{slog.String("request", "second")},
			},
			want: []slog.Attr{
				slog.Group("request", "method", "GET"),
			},
		},
		{
			name: "multiple unnamed groups",
			groups: [][]slog.Attr{
				{slog.Group("", "service", "gateway")},
				{slog.Group("", "runtime", "host")},
			},
			want: []slog.Attr{
				slog.String("service", "gateway"),
				slog.String("runtime", "host"),
			},
		},
		{
			name: "scalar precedes inline group",
			groups: [][]slog.Attr{
				{slog.String("key", "outer")},
				{slog.Group("", "key", "inner", "other", 42)},
			},
			want: []slog.Attr{
				slog.String("key", "outer"),
				slog.Int("other", 42),
			},
		},
		{
			name: "inline group precedes scalar",
			groups: [][]slog.Attr{
				{slog.Group("", "key", "outer")},
				{slog.String("key", "inner")},
			},
			want: []slog.Attr{
				slog.String("key", "outer"),
			},
		},
		{
			name: "nested unnamed groups",
			groups: [][]slog.Attr{
				{
					slog.Group("",
						slog.String("a", "first"),
						slog.Group("",
							slog.String("a", "second"),
							slog.String("b", "third"),
						),
					),
					slog.String("c", "fourth"),
				},
			},
			want: []slog.Attr{
				slog.String("a", "first"),
				slog.String("b", "third"),
				slog.String("c", "fourth"),
			},
		},
		{
			name: "empty named group does not reserve key",
			groups: [][]slog.Attr{
				{slog.Group("request")},
				{slog.String("request", "value")},
			},
			want: []slog.Attr{
				slog.String("request", "value"),
			},
		},
		{
			name: "empty unnamed group",
			groups: [][]slog.Attr{
				{
					slog.Group(""),
					slog.String("key", "value"),
				},
			},
			want: []slog.Attr{
				slog.String("key", "value"),
			},
		},
		{
			name: "empty scalar key",
			groups: [][]slog.Attr{
				{
					slog.String("", "first"),
					slog.String("", "second"),
					slog.Group("", "key", "value"),
				},
			},
			want: []slog.Attr{
				slog.String("", "first"),
				slog.String("key", "value"),
			},
		},
		{
			name: "named group contents remain unchanged",
			groups: [][]slog.Attr{
				{
					slog.Group("request",
						slog.String("key", "first"),
						slog.String("key", "second"),
						slog.Group("", "inline", "value"),
					),
				},
			},
			want: []slog.Attr{
				slog.Group("request",
					slog.String("key", "first"),
					slog.String("key", "second"),
					slog.Group("", "inline", "value"),
				),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Merge(tt.groups...)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMerge_SliceOwnership(t *testing.T) {
	first := []slog.Attr{
		slog.String("key", "first"),
		slog.String("other", "value"),
	}

	second := []slog.Attr{
		slog.String("key", "second"),
		slog.Int("number", 42),
	}

	firstBefore := append([]slog.Attr(nil), first...)
	secondBefore := append([]slog.Attr(nil), second...)

	got := Merge(first, second)

	if len(got) != 3 {
		t.Fatalf("got %d attributes, want 3", len(got))
	}

	if !reflect.DeepEqual(first, firstBefore) {
		t.Fatal("first input slice was modified")
	}

	if !reflect.DeepEqual(second, secondBefore) {
		t.Fatal("second input slice was modified")
	}

	got[0] = slog.String("changed", "output")
	got[2] = slog.Int("changed", 99)

	if !reflect.DeepEqual(first, firstBefore) {
		t.Error("output aliases first input slice")
	}

	if !reflect.DeepEqual(second, secondBefore) {
		t.Error("output aliases second input slice")
	}
}
