package logx

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"
)

func TestContext_NilLoggerFallback(t *testing.T) {
	ctx := WithLogger(context.Background(), nil)

	if got := FromContext(ctx); got != slog.Default() {
		t.Fatal("expected default logger for stored nil logger")
	}
}

func TestContext_NilLoggerShadowsParent(t *testing.T) {
	logger := slog.New(slog.DiscardHandler)

	parent := WithLogger(context.Background(), logger)
	child := WithLogger(parent, nil)

	if got := FromContext(child); got != slog.Default() {
		t.Error("expected default logger in child context")
	}

	if got := FromContext(parent); got != logger {
		t.Error("parent logger was modified")
	}
}

func TestContext_Cancellation(t *testing.T) {
	parent, cancel := context.WithCancel(context.Background())
	defer cancel()

	logger := slog.New(slog.DiscardHandler)
	ctx := WithLogger(parent, logger)

	cancel()

	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("parent cancellation did not propagate")
	}

	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Errorf("unexpected context error: %v", ctx.Err())
	}

	if FromContext(ctx) != logger {
		t.Error("cancellation changed the stored logger")
	}
}

func TestContext_Deadline(t *testing.T) {
	deadline := time.Now().Add(time.Hour)

	parent, cancel := context.WithDeadline(
		context.Background(),
		deadline,
	)
	defer cancel()

	logger := slog.New(slog.DiscardHandler)
	ctx := WithLogger(parent, logger)

	got, ok := ctx.Deadline()

	if !ok || !got.Equal(deadline) {
		t.Errorf("got deadline %v, want %v", got, deadline)
	}

	if FromContext(ctx) != logger {
		t.Error("stored logger was not preserved")
	}
}

func TestContext_ValuePreservation(t *testing.T) {
	type key struct{}

	parent := context.WithValue(
		context.Background(),
		key{},
		"preserved",
	)

	logger := slog.New(slog.DiscardHandler)
	ctx := WithLogger(parent, logger)

	if got := ctx.Value(key{}); got != "preserved" {
		t.Errorf("parent context value was not preserved: %v", got)
	}

	if FromContext(ctx) != logger {
		t.Error("stored logger was not preserved")
	}
}

func TestContext_DefaultLoggerUnchanged(t *testing.T) {
	before := slog.Default()

	logger := slog.New(slog.DiscardHandler)
	ctx := WithLogger(context.Background(), logger)

	if FromContext(ctx) != logger {
		t.Error("stored logger was not preserved")
	}

	if slog.Default() != before {
		t.Error("global default logger was modified")
	}
}
