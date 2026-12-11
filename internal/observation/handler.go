package observation

import (
	"context"
	"log/slog"
)

// Handler observes errors returned by an underlying slog.Handler.
//
// Derived handlers share the originating observation state.
// The underlying handler retains responsibility for record
// delivery and its own concurrency guarantees.
type Handler struct {
	next  slog.Handler
	state *State
}

var _ slog.Handler = (*Handler)(nil)

// NewHandler wraps a handler using the supplied observation state.
//
// Both the underlying handler and state must be non-nil.
func NewHandler(next slog.Handler, state *State) *Handler {
	return &Handler{
		next:  next,
		state: state,
	}
}

// Enabled delegates filtering to the underlying handler.
func (h *Handler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

// Handle delegates record delivery and observes returned errors.
//
// Successful calls do not access the observation state.
// Failed calls retain and return the original handler error.
func (h *Handler) Handle(ctx context.Context, record slog.Record) error {
	err := h.next.Handle(ctx, record)
	if err != nil {
		h.state.Record(err)
	}

	return err
}

// WithAttrs derives a handler sharing the original observation state.
func (h *Handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return NewHandler(h.next.WithAttrs(attrs), h.state)
}

// WithGroup derives a handler sharing the original observation state.
func (h *Handler) WithGroup(name string) slog.Handler {
	return NewHandler(h.next.WithGroup(name), h.state)
}
