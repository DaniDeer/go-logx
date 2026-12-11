package logx

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"
)

type testHandler struct {
	enabled   func(context.Context, slog.Level) bool
	handle    func(context.Context, slog.Record) error
	withAttrs func([]slog.Attr) slog.Handler
	withGroup func(string) slog.Handler
}

func (h *testHandler) Enabled(
	ctx context.Context,
	level slog.Level,
) bool {
	if h.enabled != nil {
		return h.enabled(ctx, level)
	}

	return true
}

func (h *testHandler) Handle(
	ctx context.Context,
	record slog.Record,
) error {
	if h.handle != nil {
		return h.handle(ctx, record)
	}

	return nil
}

func (h *testHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if h.withAttrs != nil {
		return h.withAttrs(attrs)
	}

	return h
}

func (h *testHandler) WithGroup(name string) slog.Handler {
	if h.withGroup != nil {
		return h.withGroup(name)
	}

	return h
}

var _ slog.Handler = (*testHandler)(nil)

func TestMultiHandler_IndividualLevelFiltering(t *testing.T) {
	ctx := context.Background()

	debugCalls := 0
	errorCalls := 0

	debugHandler := &testHandler{
		enabled: func(_ context.Context, level slog.Level) bool {
			return level >= slog.LevelDebug
		},
		handle: func(context.Context, slog.Record) error {
			debugCalls++
			return nil
		},
	}

	errorHandler := &testHandler{
		enabled: func(_ context.Context, level slog.Level) bool {
			return level >= slog.LevelError
		},
		handle: func(context.Context, slog.Record) error {
			errorCalls++
			return nil
		},
	}

	logger := slog.New(NewMultiHandler(debugHandler, errorHandler))

	logger.InfoContext(ctx, "informational event")

	if debugCalls != 1 || errorCalls != 0 {
		t.Errorf(
			"INFO dispatch: debug=%d, error=%d; want 1, 0",
			debugCalls,
			errorCalls,
		)
	}

	logger.ErrorContext(ctx, "error event")

	if debugCalls != 2 || errorCalls != 1 {
		t.Errorf(
			"ERROR dispatch: debug=%d, error=%d; want 2, 1",
			debugCalls,
			errorCalls,
		)
	}
}

func TestMultiHandler_ErrorAggregation(t *testing.T) {
	ctx := context.Background()

	errFirst := errors.New("first handler failure")
	errSecond := errors.New("second handler failure")

	var calls []int

	handlers := []slog.Handler{
		&testHandler{
			handle: func(context.Context, slog.Record) error {
				calls = append(calls, 1)
				return errFirst
			},
		},
		&testHandler{
			handle: func(context.Context, slog.Record) error {
				calls = append(calls, 2)
				return nil
			},
		},
		&testHandler{
			handle: func(context.Context, slog.Record) error {
				calls = append(calls, 3)
				return errSecond
			},
		},
	}

	handler := NewMultiHandler(handlers...)

	record := slog.NewRecord(
		time.Time{},
		slog.LevelInfo,
		"test event",
		0,
	)

	err := handler.Handle(ctx, record)

	if !errors.Is(err, errFirst) {
		t.Error("first handler error is missing")
	}

	if !errors.Is(err, errSecond) {
		t.Error("second handler error is missing")
	}

	if len(calls) != 3 {
		t.Fatalf("executed %d handlers; want 3", len(calls))
	}

	for i, call := range calls {
		if call != i+1 {
			t.Errorf(
				"handler call %d: got %d; want %d",
				i,
				call,
				i+1,
			)
		}
	}
}

func TestMultiHandler_ConstructorSliceOwnership(t *testing.T) {
	originalCalls := 0
	replacementCalls := 0

	original := &testHandler{
		handle: func(context.Context, slog.Record) error {
			originalCalls++
			return nil
		},
	}

	replacement := &testHandler{
		handle: func(context.Context, slog.Record) error {
			replacementCalls++
			return nil
		},
	}

	handlers := []slog.Handler{original}

	handler := NewMultiHandler(handlers...)

	handlers[0] = replacement

	record := slog.NewRecord(
		time.Time{},
		slog.LevelInfo,
		"test event",
		0,
	)

	if err := handler.Handle(context.Background(), record); err != nil {
		t.Fatal(err)
	}

	if originalCalls != 1 || replacementCalls != 0 {
		t.Errorf(
			"dispatch: original=%d, replacement=%d; want 1, 0",
			originalCalls,
			replacementCalls,
		)
	}
}

func TestMultiHandler_AttributeSliceOwnership(t *testing.T) {
	first := &testHandler{
		withAttrs: func(attrs []slog.Attr) slog.Handler {
			attrs[0] = slog.String("service", "modified")
			return &testHandler{}
		},
	}

	var observed slog.Attr

	second := &testHandler{
		withAttrs: func(attrs []slog.Attr) slog.Handler {
			observed = attrs[0]
			return &testHandler{}
		},
	}

	handler := NewMultiHandler(first, second)

	attrs := []slog.Attr{
		slog.String("service", "original"),
	}

	_ = handler.WithAttrs(attrs)

	if observed.Value.String() != "original" {
		t.Errorf(
			"second handler received %q; want original",
			observed.Value.String(),
		)
	}
}

func TestMultiHandler_Enabled(t *testing.T) {
	ctx := context.Background()

	disabled := &testHandler{
		enabled: func(context.Context, slog.Level) bool {
			return false
		},
	}

	enabled := &testHandler{
		enabled: func(context.Context, slog.Level) bool {
			return true
		},
	}

	tests := []struct {
		name     string
		handlers []slog.Handler
		want     bool
	}{
		{
			name: "empty",
			want: false,
		},
		{
			name:     "all disabled",
			handlers: []slog.Handler{disabled, disabled},
			want:     false,
		},
		{
			name:     "one enabled",
			handlers: []slog.Handler{disabled, enabled},
			want:     true,
		},
		{
			name:     "all enabled",
			handlers: []slog.Handler{enabled, enabled},
			want:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewMultiHandler(tt.handlers...)

			if got := handler.Enabled(ctx, slog.LevelInfo); got != tt.want {
				t.Errorf("Enabled() = %t; want %t", got, tt.want)
			}
		})
	}
}

func TestMultiHandler_RecordIsolation(t *testing.T) {
	var firstRecord slog.Record
	var secondRecord slog.Record

	first := &testHandler{
		handle: func(_ context.Context, record slog.Record) error {
			record.AddAttrs(slog.String("first", "value"))
			firstRecord = record
			return nil
		},
	}

	second := &testHandler{
		handle: func(_ context.Context, record slog.Record) error {
			record.AddAttrs(slog.String("second", "value"))
			secondRecord = record
			return nil
		},
	}

	handler := NewMultiHandler(first, second)

	record := slog.NewRecord(
		time.Time{},
		slog.LevelInfo,
		"test event",
		0,
	)

	for i := 0; i < 16; i++ {
		record.AddAttrs(slog.Int("attribute", i))
	}

	originalCount := record.NumAttrs()

	if err := handler.Handle(context.Background(), record); err != nil {
		t.Fatal(err)
	}

	checkRecord := func(
		name string,
		received slog.Record,
		expectedKey string,
	) {
		t.Helper()

		if got := received.NumAttrs(); got != originalCount+1 {
			t.Errorf(
				"%s: attribute count = %d; want %d",
				name,
				got,
				originalCount+1,
			)
		}

		var last slog.Attr

		received.Attrs(func(attr slog.Attr) bool {
			last = attr
			return true
		})

		if last.Key != expectedKey {
			t.Errorf(
				"%s: last attribute = %q; want %q",
				name,
				last.Key,
				expectedKey,
			)
		}
	}

	checkRecord("first", firstRecord, "first")
	checkRecord("second", secondRecord, "second")

	if record.NumAttrs() != originalCount {
		t.Error("original record attribute count changed")
	}
}

func TestMultiHandler_NilAndEmptyHandlers(t *testing.T) {
	ctx := context.Background()

	record := slog.NewRecord(
		time.Time{},
		slog.LevelInfo,
		"test event",
		0,
	)

	tests := []struct {
		name    string
		handler slog.Handler
	}{
		{
			name:    "empty constructor",
			handler: NewMultiHandler(),
		},
		{
			name:    "nil handler",
			handler: NewMultiHandler(nil),
		},
		{
			name:    "multiple nil handlers",
			handler: NewMultiHandler(nil, nil),
		},
		{
			name:    "zero value",
			handler: &MultiHandler{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.handler.Enabled(ctx, slog.LevelInfo) {
				t.Error("empty handler must be disabled")
			}

			if err := tt.handler.Handle(ctx, record); err != nil {
				t.Errorf("Handle() returned %v; want nil", err)
			}

			derived := tt.handler.
				WithAttrs([]slog.Attr{slog.String("key", "value")}).
				WithGroup("group")

			if derived.Enabled(ctx, slog.LevelInfo) {
				t.Error("derived empty handler must be disabled")
			}

			if err := derived.Handle(ctx, record); err != nil {
				t.Errorf("derived Handle() returned %v; want nil", err)
			}
		})
	}
}

func TestMultiHandler_MixedNilHandlers(t *testing.T) {
	calls := 0

	child := &testHandler{
		handle: func(context.Context, slog.Record) error {
			calls++
			return nil
		},
	}

	handler := NewMultiHandler(nil, child, nil)

	logger := slog.New(handler)
	logger.Info("test event")

	if calls != 1 {
		t.Errorf("handler calls = %d; want 1", calls)
	}
}

func TestMultiHandler_EmptyDerivation(t *testing.T) {
	attrCalls := 0
	groupCalls := 0

	child := &testHandler{
		withAttrs: func([]slog.Attr) slog.Handler {
			attrCalls++
			return &testHandler{}
		},
		withGroup: func(string) slog.Handler {
			groupCalls++
			return &testHandler{}
		},
	}

	handler := NewMultiHandler(child)

	_ = handler.WithAttrs(nil)
	_ = handler.WithAttrs([]slog.Attr{})
	_ = handler.WithGroup("")

	if attrCalls != 0 {
		t.Errorf("empty WithAttrs calls = %d; want 0", attrCalls)
	}

	if groupCalls != 0 {
		t.Errorf("empty WithGroup calls = %d; want 0", groupCalls)
	}
}

func TestMultiHandler_DynamicLevels(t *testing.T) {
	var firstOutput bytes.Buffer
	var secondOutput bytes.Buffer

	var firstLevel slog.LevelVar
	var secondLevel slog.LevelVar

	firstLevel.Set(slog.LevelDebug)
	secondLevel.Set(slog.LevelError)

	logger := slog.New(NewMultiHandler(
		slog.NewJSONHandler(&firstOutput, &slog.HandlerOptions{
			Level: &firstLevel,
		}),
		slog.NewJSONHandler(&secondOutput, &slog.HandlerOptions{
			Level: &secondLevel,
		}),
	))

	logger.Info("before level change")

	firstLevel.Set(slog.LevelError)
	secondLevel.Set(slog.LevelDebug)

	logger.Info("after level change")

	logger.Error("error event")

	checks := []struct {
		name   string
		output string
		want   []string
		absent string
	}{
		{
			name:   "first",
			output: firstOutput.String(),
			want:   []string{"before level change", "error event"},
			absent: "after level change",
		},
		{
			name:   "second",
			output: secondOutput.String(),
			want:   []string{"after level change", "error event"},
			absent: "before level change",
		},
	}

	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			for _, message := range check.want {
				if !strings.Contains(check.output, message) {
					t.Errorf("missing message %q", message)
				}
			}

			if strings.Contains(check.output, check.absent) {
				t.Errorf("unexpected message %q", check.absent)
			}

			if got := strings.Count(check.output, "\n"); got != 2 {
				t.Errorf("record count = %d; want 2", got)
			}
		})
	}
}

func TestMultiHandler_DisabledHandlerErrors(t *testing.T) {
	disabledError := errors.New("disabled handler failure")

	disabledCalls := 0
	enabledCalls := 0

	handler := NewMultiHandler(
		&testHandler{
			enabled: func(context.Context, slog.Level) bool {
				return false
			},
			handle: func(context.Context, slog.Record) error {
				disabledCalls++
				return disabledError
			},
		},
		&testHandler{
			handle: func(context.Context, slog.Record) error {
				enabledCalls++
				return nil
			},
		},
	)

	record := slog.NewRecord(
		time.Time{},
		slog.LevelInfo,
		"test event",
		0,
	)

	if err := handler.Handle(context.Background(), record); err != nil {
		t.Errorf("unexpected handler error: %v", err)
	}

	if disabledCalls != 0 || enabledCalls != 1 {
		t.Errorf(
			"dispatch: disabled=%d, enabled=%d; want 0, 1",
			disabledCalls,
			enabledCalls,
		)
	}
}

func TestMultiHandler_RetainedAttributeOwnership(t *testing.T) {
	var firstAttrs []slog.Attr
	var secondAttrs []slog.Attr

	handler := NewMultiHandler(
		&testHandler{
			withAttrs: func(attrs []slog.Attr) slog.Handler {
				firstAttrs = attrs
				return &testHandler{}
			},
		},
		&testHandler{
			withAttrs: func(attrs []slog.Attr) slog.Handler {
				secondAttrs = attrs
				return &testHandler{}
			},
		},
	)

	_ = handler.WithAttrs([]slog.Attr{
		slog.String("service", "original"),
	})

	firstAttrs[0] = slog.String("service", "first")

	if got := secondAttrs[0].Value.String(); got != "original" {
		t.Errorf("second handler attribute = %q; want original", got)
	}

	secondAttrs[0] = slog.String("service", "second")

	if got := firstAttrs[0].Value.String(); got != "first" {
		t.Errorf("first handler attribute = %q; want first", got)
	}
}
