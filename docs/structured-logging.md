# Structured logging

`go-logx` returns `*slog.Logger`; handlers and derived loggers use Go's standard structured logging API. Use structured key/value attributes rather than embedding operational fields in message text.

```go
logger.Info("request completed",
    "method", request.Method,
    "status", statusCode,
    "duration", elapsed,
)
```

Derive component or request loggers with the standard `With` and `WithGroup` methods. Logger propagation through `context.Context` is documented in the [package API](https://pkg.go.dev/github.com/DaniDeer/go-logx/logx) and [README](https://github.com/DaniDeer/go-logx#logger-propagation-strategy).

Console filtering and encoding are configurable. File output uses JSON; its
filtering is independent, but its encoding is not separately configurable. The
current file backend is transitional; see [sinks and lifecycle](sinks-lifecycle.md)
for its operational boundary.
