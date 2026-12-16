package logx_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"

	"github.com/DaniDeer/go-logx/attr"
	"github.com/DaniDeer/go-logx/errx"
	"github.com/DaniDeer/go-logx/internal/testutil"
	"github.com/DaniDeer/go-logx/logx"
)

func decodeIntegrationRecords(
	t *testing.T,
	data []byte,
) []map[string]any {
	t.Helper()

	var records []map[string]any

	for _, line := range bytes.Split(
		bytes.TrimSpace(data),
		[]byte("\n"),
	) {
		var record map[string]any

		if err := json.Unmarshal(line, &record); err != nil {
			t.Fatalf("decode diagnostic record: %v", err)
		}

		records = append(records, record)
	}

	return records
}

func integrationGroup(
	t *testing.T,
	record map[string]any,
	key string,
) map[string]any {
	t.Helper()

	group, ok := record[key].(map[string]any)
	if !ok {
		t.Fatalf("missing structured group %q: %v", key, record[key])
	}

	return group
}

func assertIntegrationValue(
	t *testing.T,
	record map[string]any,
	key string,
	want any,
) {
	t.Helper()

	if got := record[key]; !reflect.DeepEqual(got, want) {
		t.Errorf("%s = %v; want %v", key, got, want)
	}
}

func assertIntegrationStack(
	t *testing.T,
	diagnostic map[string]any,
) {
	t.Helper()

	stack, ok := diagnostic["stack_trace"].([]any)
	if !ok || len(stack) == 0 {
		t.Fatal("missing diagnostic stack")
	}
}

func TestComponentIntegration_Factory(t *testing.T) {
	path := filepath.Join(testutil.TempDir(t), "integration.jsonl")

	result, err := logx.New(logx.Config{
		File: &logx.FileConfig{
			Filename: path,
			Level:    slog.LevelInfo,
		},
		DefaultAttrs: []slog.Attr{
			slog.String("service", "integration"),
		},
		Build: &logx.BuildInfo{
			Version: "v1.2.3",
			Commit:  "test-commit",
			Date:    "2026-12-11",
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	cleaned := false

	t.Cleanup(func() {
		if !cleaned {
			if err := result.Cleanup(); err != nil {
				t.Errorf("cleanup logger: %v", err)
			}
		}
	})

	ctx := logx.WithLogger(
		t.Context(),
		result.Logger.With(
			attr.Group("request",
				slog.String("id", "req-42"),
			),
		),
	)

	requestLogger := logx.FromContext(ctx)

	failure := errx.Wrap(
		errx.New("storage unavailable",
			"component", "storage",
			"retryable", true,
		),
		"operation failed",
		"component", "service",
	)

	requestLogger.DebugContext(ctx, "filtered event")

	requestLogger.ErrorContext(ctx, "request failed",
		slog.Any("error", failure),
	)

	payload := attr.Merge(
		attr.Args("component", "reporting"),
		errx.Attrs(failure),
	)

	requestLogger.LogAttrs(
		ctx,
		slog.LevelInfo,
		"diagnostic context",
		payload...,
	)

	result.Logger.Info("service stopped")

	err = result.Cleanup()
	cleaned = true

	if err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path) //nolint:gosec // G304: path is confined to t.TempDir with a constant filename.
	if err != nil {
		t.Fatal(err)
	}

	records := decodeIntegrationRecords(t, data)
	if len(records) != 3 {
		t.Fatalf("record count = %d; want 3", len(records))
	}

	for _, record := range records {
		assertIntegrationValue(t, record, "service", "integration")

		build := integrationGroup(t, record, "build")
		assertIntegrationValue(t, build, "version", "v1.2.3")
		assertIntegrationValue(t, build, "commit", "test-commit")
	}

	assertIntegrationValue(t, records[0], "msg", "request failed")
	assertIntegrationValue(t, records[1], "msg", "diagnostic context")
	assertIntegrationValue(t, records[2], "msg", "service stopped")

	for _, record := range records[:2] {
		request := integrationGroup(t, record, "request")
		assertIntegrationValue(t, request, "id", "req-42")
	}

	if _, exists := records[2]["request"]; exists {
		t.Fatal("request attributes leaked into parent logger")
	}

	diagnostic := integrationGroup(t, records[0], "error")

	assertIntegrationValue(t, diagnostic,
		"message", "operation failed: storage unavailable")
	assertIntegrationValue(t, diagnostic, "component", "service")
	assertIntegrationValue(t, diagnostic, "retryable", true)
	assertIntegrationStack(t, diagnostic)

	cause := integrationGroup(t, diagnostic, "cause")
	assertIntegrationValue(t, cause, "component", "storage")

	assertIntegrationValue(t, records[1], "component", "reporting")
	assertIntegrationValue(t, records[1], "retryable", true)
}

func integrationErrorTree() error {
	return errx.With(
		errx.Join(
			errx.New("read failed", "operation", "read"),
			errx.New("write failed", "operation", "write"),
		),
		"batch_id", "batch-42",
	)
}

func assertIntegrationTree(
	t *testing.T,
	diagnostic map[string]any,
) {
	t.Helper()

	assertIntegrationValue(t, diagnostic, "batch_id", "batch-42")

	if _, exists := diagnostic["operation"]; exists {
		t.Fatal("branch attribute leaked into shared context")
	}

	aggregate := integrationGroup(t, diagnostic, "cause")

	for _, branch := range []struct {
		index     string
		operation string
	}{
		{"0", "read"},
		{"1", "write"},
	} {
		node := integrationGroup(t, aggregate, branch.index)

		assertIntegrationValue(t, node, "operation", branch.operation)
		assertIntegrationValue(t, node, "message", branch.operation+" failed")
		assertIntegrationStack(t, node)

		if _, exists := node["batch_id"]; exists {
			t.Fatal("shared attribute leaked into branch")
		}
	}
}

func TestComponentIntegration_MultiHandler(t *testing.T) {
	var textOutput, jsonOutput bytes.Buffer

	logger := slog.New(logx.NewMultiHandler(
		slog.NewTextHandler(&textOutput, nil),
		slog.NewJSONHandler(&jsonOutput, nil),
	)).With("service", "integration").
		WithGroup("request").
		With("id", "req-42")

	ctx := logx.WithLogger(t.Context(), logger)

	logx.FromContext(ctx).ErrorContext(ctx, "batch failed",
		slog.Any("error", integrationErrorTree()),
	)

	records := decodeIntegrationRecords(t, jsonOutput.Bytes())
	if len(records) != 1 {
		t.Fatalf("record count = %d; want 1", len(records))
	}

	assertIntegrationValue(t, records[0], "service", "integration")
	assertIntegrationValue(t, records[0], "msg", "batch failed")

	request := integrationGroup(t, records[0], "request")
	assertIntegrationValue(t, request, "id", "req-42")

	assertIntegrationTree(t, integrationGroup(t, request, "error"))

	for _, expected := range []string{
		"service=integration",
		"request.id=req-42",
		"request.error.batch_id=batch-42",
		"request.error.cause.0.operation=read",
		"request.error.cause.1.operation=write",
	} {
		if !bytes.Contains(textOutput.Bytes(), []byte(expected)) {
			t.Errorf("text diagnostic missing %q", expected)
		}
	}
}

func TestComponentIntegration_Concurrent(t *testing.T) {
	const (
		workers = 8
		events  = 16
	)

	var outputs [2]bytes.Buffer

	logger := slog.New(logx.NewMultiHandler(
		slog.NewJSONHandler(&outputs[0], nil),
		slog.NewJSONHandler(&outputs[1], nil),
	)).With("service", "integration")

	parent := logx.WithLogger(t.Context(), logger)
	failure := integrationErrorTree()

	start := make(chan struct{})
	var wg sync.WaitGroup

	for worker := 0; worker < workers; worker++ {
		wg.Add(1)

		go func(worker int) {
			defer wg.Done()

			<-start

			ctx := logx.WithLogger(
				parent,
				logx.FromContext(parent).With("worker", worker),
			)

			for sequence := 0; sequence < events; sequence++ {
				logx.FromContext(ctx).LogAttrs(
					ctx,
					slog.LevelError,
					"worker failure",
					slog.Int("sequence", sequence),
					slog.Any("error", failure),
				)
			}
		}(worker)
	}

	close(start)
	wg.Wait()

	for sink := range outputs {
		t.Run(fmt.Sprintf("sink_%d", sink), func(t *testing.T) {
			records := decodeIntegrationRecords(
				t,
				outputs[sink].Bytes(),
			)

			if len(records) != workers*events {
				t.Fatalf("record count = %d; want %d",
					len(records), workers*events)
			}

			seen := make(map[[2]int]bool, workers*events)

			for _, record := range records {
				assertIntegrationValue(t, record, "service", "integration")
				assertIntegrationValue(t, record, "msg", "worker failure")

				worker, workerOK := record["worker"].(float64)
				sequence, sequenceOK := record["sequence"].(float64)

				if !workerOK || !sequenceOK ||
					worker < 0 || worker >= workers ||
					sequence < 0 || sequence >= events ||
					worker != float64(int(worker)) ||
					sequence != float64(int(sequence)) {
					t.Fatalf("invalid record identity: %v", record)
				}

				id := [2]int{int(worker), int(sequence)}

				if seen[id] {
					t.Fatalf("duplicate record: %v", id)
				}

				seen[id] = true

				assertIntegrationTree(
					t,
					integrationGroup(t, record, "error"),
				)
			}
		})
	}
}
