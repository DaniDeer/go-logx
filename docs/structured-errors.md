# Structured errors

The `errx` package composes errors using Go's standard wrapping and multi-error inspection semantics, then exposes bounded structured diagnostic values for logging. Callers can continue using `errors.Is` and `errors.As` on the returned errors.

The architecture document is the authoritative description of traversal bounds, attribute precedence, ownership, stack providers, and trust boundaries. The [multi-error example](https://github.com/DaniDeer/go-logx/tree/main/examples/multi-error) and [pkg/errors integration module](https://github.com/DaniDeer/go-logx/tree/main/examples/pkg-errors) show usage.

Diagnostic rendering is not a sandbox for arbitrary third-party error or attribute implementations. See the [security and quality findings](quality.md).
