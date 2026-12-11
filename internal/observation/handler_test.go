package observation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"
	"time"
)

// probeHandler provides instance-local handler fault injection
// and records the arguments passed to its methods.
type probeHandler struct {
	enabled    bool
	enabledCtx context.Context
	level      slog.Level

	handleCalls int
	handleCtx   context.Context
	record      slog.Record
	handleErr   error
}

var _ slog.Handler = (*probeHandler)(nil)

func (h *probeHandler) Enabled(
	ctx context.Context,
	level slog.Level,
) bool {
	h.enabledCtx = ctx
	h.level = level

	return h.enabled
}

func (h *probeHandler) Handle(
	ctx context.Context,
	record slog.Record,
) error {
	h.handleCalls++
	h.handleCtx = ctx
	h.record = record.Clone()

	return h.handleErr
}

func (h *probeHandler) WithAttrs(_ []slog.Attr) slog.Handler {
	return h
}

func (h *probeHandler) WithGroup(_ string) slog.Handler {
	return h
}

func TestObservedHandler_EnabledDelegation(t *testing.T) {
	var state State

	underlying := &probeHandler{
		enabled: true,
	}

	handler := NewHandler(underlying, &state)

	ctx := t.Context()

	for _, enabled := range []bool{true, false} {
		underlying.enabled = enabled

		if got := handler.Enabled(ctx, slog.LevelWarn); got != enabled {
			t.Errorf("enabled = %t; want %t", got, enabled)
		}

		if underlying.enabledCtx != ctx {
			t.Error("enabled context was not forwarded")
		}

		if underlying.level != slog.LevelWarn {
			t.Errorf("forwarded level = %v; want WARN",
				underlying.level)
		}
	}

	if got := state.Snapshot(); got.Count != 0 {
		t.Errorf("filtering changed observation state: %+v", got)
	}
}

func TestObservedHandler_SuccessfulDelivery(t *testing.T) {
	var state State

	underlying := &probeHandler{
		enabled: true,
	}

	handler := NewHandler(underlying, &state)

	ctx := t.Context()
	stamp := time.Now()

	record := slog.NewRecord(
		stamp,
		slog.LevelInfo,
		"successful delivery",
		0,
	)

	record.AddAttrs(slog.String("component", "test"))

	if err := handler.Handle(ctx, record); err != nil {
		t.Fatal(err)
	}

	if underlying.handleCalls != 1 {
		t.Errorf("handle calls = %d; want 1",
			underlying.handleCalls)
	}

	if underlying.handleCtx != ctx {
		t.Error("handler context was not forwarded")
	}

	got := underlying.record

	if !got.Time.Equal(stamp) ||
		got.Level != slog.LevelInfo ||
		got.Message != "successful delivery" ||
		got.NumAttrs() != 1 {
		t.Errorf("record changed during delegation: %+v", got)
	}

	got.Attrs(func(attr slog.Attr) bool {
		if attr.Key != "component" ||
			attr.Value.String() != "test" {
			t.Errorf("unexpected forwarded attribute: %v", attr)
		}

		return true
	})

	snapshot := state.Snapshot()

	if snapshot.Count != 0 ||
		snapshot.First != nil ||
		snapshot.Last != nil {
		t.Errorf("successful delivery changed state: %+v", snapshot)
	}
}

func TestObservedHandler_FailurePreservation(t *testing.T) {
	var state State

	first := errors.New("first delivery failure")
	last := errors.New("last delivery failure")

	underlying := &probeHandler{
		enabled: true,
	}

	handler := NewHandler(underlying, &state)

	record := slog.NewRecord(
		time.Now(),
		slog.LevelError,
		"delivery test",
		0,
	)

	for _, fault := range []error{first, last} {
		underlying.handleErr = fault

		err := handler.Handle(t.Context(), record)

		if !errors.Is(err, fault) {
			t.Errorf("returned error = %v; want %v", err, fault)
		}
	}

	got := state.Snapshot()

	if got.Count != 2 ||
		!errors.Is(got.First, first) ||
		!errors.Is(got.Last, last) {
		t.Errorf("unexpected observation state: %+v", got)
	}

	if underlying.handleCalls != 2 {
		t.Errorf("handle calls = %d; want 2",
			underlying.handleCalls)
	}
}

func TestObservedHandler_SuccessPreservesHistory(t *testing.T) {
	var state State

	fault := errors.New("temporary delivery failure")

	underlying := &probeHandler{
		enabled:   true,
		handleErr: fault,
	}

	handler := NewHandler(underlying, &state)

	record := slog.NewRecord(
		time.Now(),
		slog.LevelInfo,
		"delivery test",
		0,
	)

	if err := handler.Handle(t.Context(), record); !errors.Is(err, fault) {
		t.Fatalf("initial handle = %v; want %v", err, fault)
	}

	underlying.handleErr = nil

	for range 5 {
		if err := handler.Handle(t.Context(), record); err != nil {
			t.Fatal(err)
		}
	}

	got := state.Snapshot()

	if got.Count != 1 ||
		!errors.Is(got.First, fault) ||
		!errors.Is(got.Last, fault) {
		t.Errorf("successful deliveries changed history: %+v", got)
	}
}

func TestObservedHandler_LoggerMethodsObserveErrors(t *testing.T) {
	var state State

	fault := errors.New("delivery failed")

	underlying := &probeHandler{
		enabled:   true,
		handleErr: fault,
	}

	logger := slog.New(NewHandler(underlying, &state))

	logger.Info("first failure")
	logger.Warn("second failure")
	logger.Error("third failure")

	got := state.Snapshot()

	if got.Count != 3 ||
		!errors.Is(got.First, fault) ||
		!errors.Is(got.Last, fault) {
		t.Errorf("logger failures were not observed: %+v", got)
	}

	if underlying.handleCalls != 3 {
		t.Errorf("handle calls = %d; want 3",
			underlying.handleCalls)
	}

	underlying.enabled = false

	logger.Info("filtered record")

	if underlying.handleCalls != 3 {
		t.Error("disabled record reached underlying handler")
	}

	if got := state.Snapshot().Count; got != 3 {
		t.Errorf("disabled record changed error count: %d", got)
	}
}

func TestObservedHandler_DerivedFormatting(t *testing.T) {
	var state State
	var output bytes.Buffer

	underlying := slog.NewJSONHandler(&output, nil)

	logger := slog.New(NewHandler(underlying, &state)).
		With("service", "observation-test").
		WithGroup("connection").
		With("id", "test-connection")

	logger.Info("connected", "port", 443)

	var record struct {
		Message    string `json:"msg"`
		Service    string `json:"service"`
		Connection struct {
			ID   string `json:"id"`
			Port int    `json:"port"`
		} `json:"connection"`
	}

	if err := json.Unmarshal(output.Bytes(), &record); err != nil {
		t.Fatal(err)
	}

	if record.Message != "connected" ||
		record.Service != "observation-test" ||
		record.Connection.ID != "test-connection" ||
		record.Connection.Port != 443 {
		t.Errorf("unexpected derived record: %+v", record)
	}

	if got := state.Snapshot().Count; got != 0 {
		t.Errorf("successful derived handler recorded %d errors", got)
	}
}
