package logx

import (
	"context"
	"errors"
	"log/slog"
	"slices"
)

// MultiHandler dispatches log records to multiple slog handlers.
//
// Its zero value is a valid, disabled handler. Child handlers must
// satisfy the concurrency contract of slog.Handler.
type MultiHandler struct {
	handlers []slog.Handler
}

var _ slog.Handler = (*MultiHandler)(nil)

// NewMultiHandler combines handlers in registration order.
//
// Nil interfaces are ignored. Non-nil interfaces must contain valid
// slog.Handler implementations. The input slice is not retained.
func NewMultiHandler(handlers ...slog.Handler) slog.Handler {
	children := make([]slog.Handler, 0, len(handlers))

	for _, handler := range handlers {
		if handler != nil {
			children = append(children, handler)
		}
	}

	return &MultiHandler{
		handlers: children,
	}
}

// Enabled reports whether at least one child handler is enabled.
func (h *MultiHandler) Enabled(
	ctx context.Context,
	level slog.Level,
) bool {
	for _, handler := range h.handlers {
		if handler.Enabled(ctx, level) {
			return true
		}
	}

	return false
}

// Handle dispatches an independent record to every enabled child.
//
// Child handlers are invoked in registration order. Returned errors
// are aggregated without preventing delivery to subsequent handlers.
func (h *MultiHandler) Handle(
	ctx context.Context,
	record slog.Record,
) error {
	var errs []error

	for _, handler := range h.handlers {
		if !handler.Enabled(ctx, record.Level) {
			continue
		}

		if err := handler.Handle(ctx, record.Clone()); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

// WithAttrs derives a handler with additional attributes.
//
// Each child receives its own attribute slice.
func (h *MultiHandler) WithAttrs(
	attrs []slog.Attr,
) slog.Handler {
	if len(attrs) == 0 {
		return h
	}

	handlers := make([]slog.Handler, 0, len(h.handlers))

	for _, handler := range h.handlers {
		handlers = append(handlers,
			handler.WithAttrs(slices.Clone(attrs)),
		)
	}

	return &MultiHandler{
		handlers: handlers,
	}
}

// WithGroup derives a handler with an additional group.
//
// An empty group name leaves the handler unchanged.
func (h *MultiHandler) WithGroup(
	name string,
) slog.Handler {
	if name == "" {
		return h
	}

	handlers := make([]slog.Handler, 0, len(h.handlers))

	for _, handler := range h.handlers {
		handlers = append(handlers,
			handler.WithGroup(name),
		)
	}

	return &MultiHandler{
		handlers: handlers,
	}
}
