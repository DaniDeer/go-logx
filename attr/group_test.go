package attr

import (
	"log/slog"
	"reflect"
	"testing"
)

func TestGroup_SlogCompatibility(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		attrs []slog.Attr
	}{
		{
			name: "named group",
			key:  "request",
			attrs: []slog.Attr{
				slog.String("method", "GET"),
				slog.Int("status", 200),
			},
		},
		{
			name: "unnamed group",
			attrs: []slog.Attr{
				slog.String("service", "gateway"),
			},
		},
		{
			name: "empty named group",
			key:  "empty",
		},
		{
			name: "empty unnamed group",
		},
		{
			name: "nested groups",
			key:  "request",
			attrs: []slog.Attr{
				slog.Group("client",
					slog.String("id", "client-1"),
				),
				slog.Group("",
					slog.String("method", "GET"),
				),
			},
		},
		{
			name: "duplicate keys preserved",
			key:  "group",
			attrs: []slog.Attr{
				slog.String("key", "first"),
				slog.String("key", "second"),
			},
		},
		{
			name: "zero attribute",
			key:  "group",
			attrs: []slog.Attr{
				{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := make([]any, len(tt.attrs))

			for i, a := range tt.attrs {
				args[i] = a
			}

			want := slog.Group(tt.key, args...)
			got := Group(tt.key, tt.attrs...)

			if got.Value.Kind() != slog.KindGroup {
				t.Fatalf(
					"got kind %v, want %v",
					got.Value.Kind(),
					slog.KindGroup,
				)
			}

			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
}
