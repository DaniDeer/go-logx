package errx_test

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"testing"

	"github.com/DaniDeer/go-logx/errx"
)

// benchmarkErrorAttrs creates deterministic, distinct attributes.
// Fixture construction is excluded from rendering measurements.
func benchmarkErrorAttrs(count int) []any {
	args := make([]any, 0, count)

	for i := range count {
		args = append(
			args,
			slog.Int(fmt.Sprintf("field_%d", i), i),
		)
	}

	return args
}

// benchmarkLinearError constructs a chain of structured error layers.
func benchmarkLinearError(depth int) error {
	root := errx.New(
		"original failure",
		"component", "database",
	)

	for i := 1; i < depth; i++ {
		root = errx.Wrap(
			root,
			"operation failed",
			slog.Int(fmt.Sprintf("layer_%d", i), i),
		)
	}

	return root
}

// benchmarkMultiError constructs independent structured branches.
func benchmarkMultiError(width int) error {
	children := make([]error, width)

	for i := range children {
		children[i] = errx.New(
			"branch failure",
			"branch", i,
			"component", "worker",
		)
	}

	return errx.Join(children...)
}

// benchmarkNestedError constructs a mixed linear and aggregate tree.
func benchmarkNestedError() error {
	return errx.Join(
		errx.Wrap(
			benchmarkMultiError(4),
			"first batch failed",
			"batch", "first",
		),
		errx.With(
			benchmarkMultiError(4),
			"batch", "second",
		),
	)
}

func BenchmarkErrorConstruction(b *testing.B) {
	plain := errors.New("original failure")
	structured := errx.New(
		"original failure",
		"component", "database",
	)

	attrs := benchmarkErrorAttrs(4)

	b.Run("New/Empty", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			_ = errx.New("failure")
		}
	})

	b.Run("New/Attrs4", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			_ = errx.New("failure", attrs...)
		}
	})

	b.Run("Wrap/Plain", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			_ = errx.Wrap(plain, "operation failed")
		}
	})

	b.Run("Wrap/Structured", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			_ = errx.Wrap(structured, "operation failed")
		}
	})

	b.Run("With/Plain", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			_ = errx.With(plain, attrs...)
		}
	})

	b.Run("With/Structured", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			_ = errx.With(structured, attrs...)
		}
	})

	for _, width := range []int{2, 8, 32} {
		b.Run(fmt.Sprintf("Join/Width%d", width), func(b *testing.B) {
			children := make([]error, width)

			for i := range children {
				children[i] = plain
			}

			b.ReportAllocs()

			for b.Loop() {
				_ = errx.Join(children...)
			}
		})
	}
}

func BenchmarkErrorContext(b *testing.B) {
	for _, depth := range []int{1, 8, 16, 32} {
		b.Run(fmt.Sprintf("Attrs/Depth%d", depth), func(b *testing.B) {
			root := benchmarkLinearError(depth)

			b.ReportAllocs()

			for b.Loop() {
				_ = errx.Attrs(root)
			}
		})
	}

	b.Run("StackFrames", func(b *testing.B) {
		root := errx.New("failure")

		provider, ok := root.(interface {
			StackFrames() []errx.StackFrame
		})
		if !ok {
			b.Fatal("structured error does not provide stack frames")
		}

		b.ReportAllocs()

		for b.Loop() {
			_ = provider.StackFrames()
		}
	})

	b.Run("StackTrace", func(b *testing.B) {
		root := errx.New("failure")

		provider, ok := root.(interface {
			StackTrace() []errx.StackFrame
		})
		if !ok {
			b.Fatal("structured error does not provide stack trace")
		}

		b.ReportAllocs()

		for b.Loop() {
			_ = provider.StackTrace()
		}
	})
}

type errorBenchmarkScenario struct {
	name  string
	build func() error
}

// errorBenchmarkScenarios provides identical fixtures for direct
// rendering and end-to-end JSON measurements.
func errorBenchmarkScenarios() []errorBenchmarkScenario {
	scenarios := []errorBenchmarkScenario{
		{
			name: "Simple/New",
			build: func() error {
				return errx.New("failure")
			},
		},
		{
			name: "Simple/Wrap",
			build: func() error {
				return errx.Wrap(
					errors.New("original failure"),
					"operation failed",
				)
			},
		},
		{
			name: "Simple/With",
			build: func() error {
				return errx.With(
					errors.New("original failure"),
					"component", "database",
				)
			},
		},
	}

	for _, depth := range []int{4, 8, 16, 32} {
		scenarios = append(
			scenarios,
			errorBenchmarkScenario{
				name: fmt.Sprintf("Linear/Depth%d", depth),
				build: func() error {
					return benchmarkLinearError(depth)
				},
			},
		)
	}

	for _, width := range []int{2, 8, 32} {
		scenarios = append(
			scenarios,
			errorBenchmarkScenario{
				name: fmt.Sprintf("Multi/Width%d", width),
				build: func() error {
					return benchmarkMultiError(width)
				},
			},
		)
	}

	scenarios = append(
		scenarios,
		errorBenchmarkScenario{
			name:  "Multi/Nested",
			build: benchmarkNestedError,
		},
	)

	for _, count := range []int{4, 16, 64} {
		scenarios = append(
			scenarios,
			errorBenchmarkScenario{
				name: fmt.Sprintf("Attrs/Count%d", count),
				build: func() error {
					return errx.New(
						"failure",
						benchmarkErrorAttrs(count)...,
					)
				},
			},
		)
	}

	return scenarios
}

func BenchmarkErrorLogValue(b *testing.B) {
	for _, scenario := range errorBenchmarkScenarios() {
		b.Run(scenario.name, func(b *testing.B) {
			root := scenario.build()

			valuer, ok := root.(slog.LogValuer)
			if !ok {
				b.Fatal("error does not implement slog.LogValuer")
			}

			b.ReportAllocs()

			for b.Loop() {
				_ = valuer.LogValue()
			}
		})
	}
}

func BenchmarkErrorJSON(b *testing.B) {
	for _, scenario := range errorBenchmarkScenarios() {
		b.Run(scenario.name, func(b *testing.B) {
			root := scenario.build()

			logger := slog.New(
				slog.NewJSONHandler(io.Discard, nil), //nolint:sloglint // Benchmark JSON encoding without output I/O.
			)

			field := slog.Any("error", root)

			b.ReportAllocs()

			for b.Loop() {
				logger.Error("operation failed", field)
			}
		})
	}
}
