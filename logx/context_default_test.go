package logx

import (
	"context"
	"log"
	"log/slog"
	"testing"
)

func TestContext_DynamicDefaultLogger(t *testing.T) {
	original := slog.Default()

	originalOutput := log.Writer()
	originalFlags := log.Flags()
	originalPrefix := log.Prefix()

	t.Cleanup(func() {
		slog.SetDefault(original)
		log.SetOutput(originalOutput)
		log.SetFlags(originalFlags)
		log.SetPrefix(originalPrefix)
	})

	first := slog.New(slog.DiscardHandler)
	second := slog.New(slog.DiscardHandler)
	stored := slog.New(slog.DiscardHandler)

	emptyCtx := context.Background()
	nilCtx := WithLogger(emptyCtx, nil)
	storedCtx := WithLogger(emptyCtx, stored)

	for _, current := range []*slog.Logger{first, second} {
		slog.SetDefault(current)

		if FromContext(emptyCtx) != current {
			t.Error("empty context did not use current default")
		}

		if FromContext(nilCtx) != current {
			t.Error("nil logger did not use current default")
		}

		if FromContext(storedCtx) != stored {
			t.Error("stored logger changed with global default")
		}

		if slog.Default() != current {
			t.Error("FromContext modified the global default")
		}
	}
}
