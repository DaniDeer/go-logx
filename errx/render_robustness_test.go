package errx

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"reflect"
	"sync"
	"testing"
)

func TestRenderRobustness_DiagnosticKeyUniqueness(t *testing.T) {
	root := Wrap(
		New(
			"inner failure",
			"message", "fake inner message",
			"stack_trace", "fake inner stack",
			"cause", "fake inner cause",
		),
		"outer failure",
		"message", "fake outer message",
		"stack_trace", "fake outer stack",
		"cause", "fake outer cause",
		"stack_status", "fake status",
		"_errx", "fake diagnostics",
		slog.Group(
			"",
			slog.String("message", "fake inline message"),
			slog.String("stack_trace", "fake inline stack"),
			slog.String("_errx", "fake inline diagnostics"),
		),
	)

	var output bytes.Buffer

	logger := slog.New(
		slog.NewJSONHandler(&output, nil),
	)

	logger.Error(
		"operation failed",
		slog.Any("error", root),
	)

	// Decode raw tokens rather than a map, because maps
	// silently discard duplicate JSON object keys.
	raw := output.Bytes()

	if !json.Valid(raw) {
		t.Fatal("invalid JSON output")
	}

	decoder := json.NewDecoder(bytes.NewReader(raw))

	type objectState struct {
		keys      map[string]struct{}
		expectKey bool
	}

	var objects []objectState
	var containers []json.Delim

	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			t.Fatalf("invalid JSON token: %v", err)
		}

		if delim, ok := token.(json.Delim); ok {
			switch delim {
			case '{', '[':
				if len(containers) > 0 &&
					containers[len(containers)-1] == '{' {
					objects[len(objects)-1].expectKey = true
				}

				containers = append(containers, delim)

				if delim == '{' {
					objects = append(
						objects,
						objectState{
							keys:      make(map[string]struct{}),
							expectKey: true,
						},
					)
				}

			case '}', ']':
				if delim == '}' {
					objects = objects[:len(objects)-1]
				}

				containers = containers[:len(containers)-1]
			}

			continue
		}

		if len(containers) == 0 ||
			containers[len(containers)-1] != '{' {
			continue
		}

		current := &objects[len(objects)-1]

		if !current.expectKey {
			current.expectKey = true
			continue
		}

		key, ok := token.(string)
		if !ok {
			t.Fatal("expected JSON object key")
		}

		if _, exists := current.keys[key]; exists {
			t.Fatalf("duplicate JSON object key %q", key)
		}

		current.keys[key] = struct{}{}
		current.expectKey = false
	}

	if len(containers) != 0 || len(objects) != 0 {
		t.Fatal("incomplete JSON token traversal")
	}

}

func TestRenderRobustness_DepthTruncation(t *testing.T) {
	root := errors.New("leaf")

	for range maxTraversalDepth {
		root = &snapshotTestLink{next: root}
	}

	got := renderTestJSON(t, Join(root))

	diagnostics := requireRenderObject(t, got["_errx"])

	if diagnostics["truncated"] != true ||
		diagnostics["depth_limited"] != true {
		t.Fatal("depth truncation was not reported")
	}

	if diagnostics["node_limited"] != false ||
		diagnostics["edge_limited"] != false {
		t.Fatal("incorrect additional truncation flags")
	}

	current := requireRenderObject(t, got["0"])
	count := 1

	for {
		cause, exists := current["cause"]
		if !exists {
			break
		}

		current = requireRenderObject(t, cause)
		count++

		if count >= maxTraversalDepth {
			t.Fatal("rendering exceeded snapshot depth")
		}
	}

	if count != maxTraversalDepth-1 {
		t.Fatalf(
			"rendered %d chain nodes, want %d",
			count,
			maxTraversalDepth-1,
		)
	}
}

func TestRenderRobustness_EdgeTruncation(t *testing.T) {
	children := make([]error, maxTraversalEdges*2)

	// Join consumes one edge before reaching the
	// external aggregate.
	children[maxTraversalEdges-2] =
		errors.New("last visible")

	children[maxTraversalEdges-1] =
		evaluationTestUnvisited{}

	root := Join(
		&snapshotTestMulti{
			children: children,
		},
	)

	got := renderTestJSON(t, root)

	aggregate := requireRenderObject(t, got["0"])

	if len(aggregate) != 1 {
		t.Fatal("unexpected aggregate branch count")
	}

	diagnostics := requireRenderObject(t, got["_errx"])

	if diagnostics["truncated"] != true ||
		diagnostics["edge_limited"] != true {
		t.Fatal("edge truncation was not reported")
	}

	if diagnostics["node_limited"] != false {
		t.Fatal("edge truncation incorrectly reported node exhaustion")
	}
}

func TestRenderRobustness_ExactNodeBudget(t *testing.T) {
	children := make([]error, maxTraversalNodes-1)

	for i := range children {
		children[i] = errors.New("failure")
	}

	got := renderTestJSON(t, Join(children...))

	if len(got) != maxTraversalNodes-1 {
		t.Fatal("exact node budget lost branches")
	}

	if _, ok := got["_errx"]; ok {
		t.Fatal("exact node budget falsely reports truncation")
	}
}

func TestRenderRobustness_ExactDepthBudget(t *testing.T) {
	root := errors.New("leaf")

	// Root Join and the terminal leaf each consume
	// one snapshot depth level.
	for range maxTraversalDepth - 2 {
		root = &snapshotTestLink{next: root}
	}

	got := renderTestJSON(t, Join(root))

	if _, ok := got["_errx"]; ok {
		t.Fatal("exact depth budget falsely reports truncation")
	}
}

func TestRenderRobustness_ExactEdgeBudget(t *testing.T) {
	children := make([]error, maxTraversalEdges-1)

	children[len(children)-1] =
		errors.New("visible")

	got := renderTestJSON(
		t,
		Join(
			&snapshotTestMulti{
				children: children,
			},
		),
	)

	if _, ok := got["_errx"]; ok {
		t.Fatal("exact edge budget falsely reports truncation")
	}

	aggregate := requireRenderObject(t, got["0"])

	if len(aggregate) != 1 {
		t.Fatal("visible branch was lost")
	}
}

func TestRenderRobustness_CyclicBranch(t *testing.T) {
	cycle := &Error{
		origin: originWith,
	}

	cycle.err = cycle

	root := Join(
		cycle,
		New(
			"independent failure",
			"component", "network",
		),
	)

	got := renderTestJSON(t, root)

	first := requireRenderObject(t, got["0"])
	second := requireRenderObject(t, got["1"])

	if first["message"] != renderUnavailableMessage {
		t.Fatal("cyclic branch message was not bounded")
	}

	if _, ok := first["cause"]; ok {
		t.Fatal("cyclic edge was reconstructed")
	}

	if second["message"] != "independent failure" ||
		second["component"] != "network" {
		t.Fatal("cycle affected independent sibling")
	}

	if _, ok := second["stack_trace"]; !ok {
		t.Fatal("independent branch stack was lost")
	}

	diagnostics := requireRenderObject(t, got["_errx"])

	if diagnostics["cycles"] != float64(1) ||
		diagnostics["truncated"] != true {
		t.Fatal("cycle diagnostics were lost")
	}
}

func TestRenderRobustness_GlobalAttributeBudget(t *testing.T) {
	count := maxRenderTotalAttrs/maxRenderNodeAttrs + 2
	children := make([]error, count)

	for i := range children {
		children[i] = New(
			"failure",
			slog.Attr{
				Key: "metadata",
				Value: slog.GroupValue(
					renderTestAttrs(
						maxRenderNodeAttrs - 1,
					)...,
				),
			},
		)
	}

	got := renderTestJSON(t, Join(children...))

	captured := 0

	for key, value := range got {
		if key == "_errx" {
			continue
		}

		branch := requireRenderObject(t, value)

		if metadata, exists := branch["metadata"]; exists {
			group := requireRenderObject(t, metadata)

			// Count the group node and its leaf attributes.
			captured += 1 + len(group)
		}
	}

	if captured != maxRenderTotalAttrs {
		t.Fatalf(
			"serialized attribute count = %d, want %d",
			captured,
			maxRenderTotalAttrs,
		)
	}

	diagnostics := requireRenderObject(t, got["_errx"])

	if diagnostics["attribute_limited"] != true ||
		diagnostics["truncated"] != true {
		t.Fatal("global attribute truncation was not reported")
	}
}

func TestRenderRobustness_ConcurrentRendering(t *testing.T) {
	root := Join(
		Wrap(
			New(
				"database failure",
				"component", "database",
			),
			"request failed",
			"request_id", "r-42",
		),
		With(
			errors.Join(
				New("network failure"),
				errors.New("timeout"),
			),
			"batch_id", "b-42",
		),
	)

	render := func() (map[string]any, error) {
		var output bytes.Buffer

		logger := slog.New(
			slog.NewJSONHandler(&output, nil),
		)

		logger.Error(
			"operation failed",
			slog.Any("error", root),
		)

		var decoded map[string]any

		err := json.Unmarshal(output.Bytes(), &decoded)
		delete(decoded, "time")

		return decoded, err
	}

	expected, err := render()
	if err != nil {
		t.Fatalf("initial rendering failed: %v", err)
	}

	var wg sync.WaitGroup

	for range 16 {
		wg.Go(func() {
			for range 32 {
				got, err := render()
				if err != nil {
					t.Errorf("concurrent rendering failed: %v", err)
					return
				}

				if !reflect.DeepEqual(got, expected) {
					t.Error("inconsistent concurrent rendering")
					return
				}
			}
		})
	}

	wg.Wait()
}
