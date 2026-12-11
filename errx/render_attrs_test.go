package errx

import (
	"fmt"
	"log/slog"
	"reflect"
	"testing"
)

func renderTestAttrs(count int) []slog.Attr {
	attrs := make([]slog.Attr, count)

	for i := range attrs {
		attrs[i] = slog.Int(
			fmt.Sprintf("field_%d", i),
			i,
		)
	}

	return attrs
}

func countRenderTestAttrs(attrs []slog.Attr) int {
	count := 0

	for _, a := range attrs {
		count++

		if a.Value.Kind() == slog.KindGroup {
			count += countRenderTestAttrs(a.Value.Group())
		}
	}

	return count
}

func TestRenderAttrs_NestedCompatibility(t *testing.T) {
	attrs := []slog.Attr{
		slog.String("component", "database"),
		slog.Group(
			"request",
			slog.String("method", "GET"),
			slog.Group(
				"metadata",
				slog.String("source", "test"),
			),
		),
		slog.Group(
			"",
			slog.String("operation", "query"),
		),
	}

	root := &evaluationTestProvider{
		message: "failure",
		attrs:   attrs,
	}

	got := evaluateTestError(root)

	if !reflect.DeepEqual(got.nodes[0].attrs, attrs) {
		t.Fatal("ordinary nested attributes changed")
	}

	if got.attrLimited {
		t.Fatal("ordinary attributes were truncated")
	}
}

func TestRenderAttrs_LocalNestedBudget(t *testing.T) {
	for _, key := range []string{"named", ""} {
		t.Run(key, func(t *testing.T) {
			root := &evaluationTestProvider{
				message: "failure",
				attrs: []slog.Attr{
					{
						Key: key,
						Value: slog.GroupValue(
							renderTestAttrs(
								maxRenderNodeAttrs + 10,
							)...,
						),
					},
				},
			}

			got := evaluateTestError(root)
			attrs := got.nodes[0].attrs

			if countRenderTestAttrs(attrs) != maxRenderNodeAttrs {
				t.Fatal("nested local budget exceeded")
			}

			if len(attrs) != 1 {
				t.Fatal("group structure was lost")
			}

			if len(attrs[0].Value.Group()) != maxRenderNodeAttrs-1 {
				t.Fatal("unexpected captured child count")
			}

			if !got.attrLimited {
				t.Fatal("nested truncation was not recorded")
			}
		})
	}
}

func TestRenderAttrs_ExactNestedBudget(t *testing.T) {
	root := &evaluationTestProvider{
		message: "failure",
		attrs: []slog.Attr{
			{
				Key: "group",
				Value: slog.GroupValue(
					renderTestAttrs(
						maxRenderNodeAttrs - 1,
					)...,
				),
			},
		},
	}

	got := evaluateTestError(root)

	if countRenderTestAttrs(got.nodes[0].attrs) != maxRenderNodeAttrs {
		t.Fatal("exact nested budget was not used")
	}

	if got.attrLimited {
		t.Fatal("exact nested budget falsely reports truncation")
	}
}

func TestRenderAttrs_GlobalNestedBudget(t *testing.T) {
	count := maxRenderTotalAttrs/maxRenderNodeAttrs + 2
	children := make([]error, count)

	for i := range children {
		children[i] = &evaluationTestProvider{
			message: "failure",
			attrs: []slog.Attr{
				{
					Key: "group",
					Value: slog.GroupValue(
						renderTestAttrs(
							maxRenderNodeAttrs - 1,
						)...,
					),
				},
			},
		}
	}

	got := evaluateTestError(Join(children...))

	total := 0

	for _, node := range got.nodes {
		total += countRenderTestAttrs(node.attrs)
	}

	if total != maxRenderTotalAttrs {
		t.Fatalf(
			"captured attributes = %d, want %d",
			total,
			maxRenderTotalAttrs,
		)
	}

	if !got.attrLimited {
		t.Fatal("global nested truncation was not recorded")
	}
}

func TestRenderAttrs_DepthBudget(t *testing.T) {
	a := slog.String("leaf", "value")

	for range maxRenderAttrDepth + 4 {
		a = slog.Group(
			"nested",
			a,
			slog.String("retained", "value"),
		)
	}

	root := &evaluationTestProvider{
		message: "failure",
		attrs: []slog.Attr{
			a,
			slog.String("sibling", "preserved"),
		},
	}

	got := evaluateTestError(root)

	if !got.attrLimited {
		t.Fatal("group depth truncation was not recorded")
	}

	attrs := got.nodes[0].attrs

	if len(attrs) != 2 {
		t.Fatal("independent sibling attribute was lost")
	}

	if attrs[1].Key != "sibling" {
		t.Fatal("group depth affected sibling capture")
	}

	depth := 0
	current := attrs[:1]

	for len(current) > 0 &&
		current[0].Value.Kind() == slog.KindGroup {
		depth++
		current = current[0].Value.Group()
	}

	if depth != maxRenderAttrDepth {
		t.Fatalf(
			"captured depth = %d, want %d",
			depth,
			maxRenderAttrDepth,
		)
	}
}

func TestRenderAttrs_ExactDepthBudget(t *testing.T) {
	a := slog.String("leaf", "value")

	for range maxRenderAttrDepth {
		a = slog.Group("nested", a)
	}

	root := &evaluationTestProvider{
		message: "failure",
		attrs:   []slog.Attr{a},
	}

	got := evaluateTestError(root)

	if got.attrLimited {
		t.Fatal("exact group depth falsely reports truncation")
	}

	if !reflect.DeepEqual(
		got.nodes[0].attrs,
		root.attrs,
	) {
		t.Fatal("valid nested group changed")
	}
}

func TestRenderAttrs_GroupOwnership(t *testing.T) {
	root := &evaluationTestProvider{
		message: "failure",
		attrs: []slog.Attr{
			slog.Group(
				"outer",
				slog.Group(
					"inner",
					slog.String("key", "original"),
				),
			),
		},
	}

	got := evaluateTestError(root)

	outer := got.nodes[0].attrs[0].Value.Group()
	inner := outer[0].Value.Group()

	inner[0] = slog.String("key", "changed")

	original := root.attrs[0].Value.Group()[0].Value.Group()

	if original[0].Value.String() != "original" {
		t.Fatal("captured group aliases original group slice")
	}
}

type renderAttrsTestLogValuer struct {
	calls int
}

func (v *renderAttrsTestLogValuer) LogValue() slog.Value {
	v.calls++

	return slog.StringValue("resolved")
}

func TestRenderAttrs_NoLogValuerResolution(t *testing.T) {
	value := &renderAttrsTestLogValuer{}

	root := &evaluationTestProvider{
		message: "failure",
		attrs: []slog.Attr{
			slog.Group(
				"metadata",
				slog.Any("value", value),
			),
		},
	}

	got := evaluateTestError(root)

	if value.calls != 0 {
		t.Fatal("attribute LogValuer was evaluated prematurely")
	}

	nested := got.nodes[0].attrs[0].Value.Group()

	if nested[0].Value.Kind() != slog.KindLogValuer {
		t.Fatal("original LogValuer contract was lost")
	}
}

func TestRenderAttrs_CyclicGroup(t *testing.T) {
	children := []slog.Attr{
		slog.String("placeholder", "value"),
	}

	group := slog.Attr{
		Key:   "cycle",
		Value: slog.GroupValue(children...),
	}

	// Construct a cyclic group through its backing slice.
	// This deliberately malformed input tests bounded capture.
	children[0] = group

	root := &evaluationTestProvider{
		message: "failure",
		attrs:   []slog.Attr{group},
	}

	got := evaluateTestError(root)

	if !got.attrLimited {
		t.Fatal("cyclic group was not truncated")
	}

	count := countRenderTestAttrs(got.nodes[0].attrs)

	if count > maxRenderNodeAttrs {
		t.Fatal("cyclic group exceeded attribute budget")
	}
}

func TestRenderJSON_NestedAttributeBudget(t *testing.T) {
	root := New(
		"failure",
		slog.Attr{
			Key: "metadata",
			Value: slog.GroupValue(
				renderTestAttrs(
					maxRenderNodeAttrs + 10,
				)...,
			),
		},
	)

	got := renderTestJSON(t, root)

	metadata := requireRenderObject(t, got["metadata"])

	if len(metadata) != maxRenderNodeAttrs-1 {
		t.Fatal("serialized group exceeded attribute budget")
	}

	diagnostics := requireRenderObject(t, got["_errx"])

	if diagnostics["attribute_limited"] != true ||
		diagnostics["truncated"] != true {
		t.Fatal("attribute truncation was not reported")
	}
}

func TestRenderJSON_BoundedUnnamedGroup(t *testing.T) {
	root := New(
		"actual failure",
		slog.Group(
			"",
			slog.String("message", "fake message"),
			slog.Attr{
				Key: "",
				Value: slog.GroupValue(
					renderTestAttrs(
						maxRenderNodeAttrs + 10,
					)...,
				),
			},
		),
	)

	got := renderTestJSON(t, root)

	if got["message"] != "actual failure" {
		t.Fatal("inline group bypassed reserved-key protection")
	}

	// Three attribute nodes were consumed by the two
	// groups and the reserved message attribute.
	if len(got)-3 != maxRenderNodeAttrs-3 {
		t.Fatal("inline group exceeded attribute budget")
	}

	diagnostics := requireRenderObject(t, got["_errx"])

	if diagnostics["attribute_limited"] != true {
		t.Fatal("inline group truncation was not reported")
	}
}
