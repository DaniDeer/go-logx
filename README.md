# go-logx

A structured logging library for Go 1.26.2 and later built on the standard `log/slog` package. Provides a logger factory with console and rotating file output, structured errors with automatic attribute extraction, and context-based logger propagation — with no custom logging framework required.

## Installation

```bash
go get github.com/DaniDeer/go-logx
```

## Quick Start

```go
package main

import (
    "fmt"
    "log/slog"
    "os"

    "github.com/DaniDeer/go-logx/errx"
    "github.com/DaniDeer/go-logx/logx"
)

func main() {
    logger, cleanup, err := logx.New(logx.Config{
        Level:       slog.LevelDebug,
        AddSource:   true,
        Console:     true,
        ConsoleJSON: false,
        File:        "app.log",
        FileLevel:   slog.LevelInfo,
    })
    if err != nil {
        fmt.Fprintf(os.Stderr, "failed to initialize logger: %v\n", err)
        os.Exit(1)
    }
    defer func() {
        if err := cleanup(); err != nil {
            fmt.Fprintf(os.Stderr, "failed to clean up logger: %v\n", err)
        }
    }()

    err = errx.Wrap(
        fmt.Errorf("database timeout"),
        "purchase failed",
        "purchase_id", "p-123",
        "user_id", "u-42",
    )

    logger.Error("request failed", slog.Any("error", err))
}
```

## Packages

### `logx` — Logger Factory

`logx.New(Config)` returns a `*slog.Logger`, a `Cleanup` func, and an error. The logger fans out to all configured sinks.

#### Config

| Field | Type | Description |
| -------------- | ------------- | ---------------------------------------------------------------------------------------------------------- |
| `Level` | `slog.Level` | Minimum log level for console output |
| `AddSource` | `bool` | Include source file and line number |
| `Console` | `bool` | Enable console output (writes to `os.Stderr`) |
| `ConsoleJSON` | `bool` | Use JSON format for console (default: text) |
| `File` | `string` | Log file path; empty disables file output |
| `FileLevel` | `slog.Level` | Minimum log level for file output |
| `DefaultAttrs` | `[]slog.Attr` | Attrs attached to every log line (service name, region, env, …) |
| `Build` | `*BuildInfo` | Adds a `build.*` group to every log line; `build.go` (Go runtime version) is always included automatically |

`BuildInfo` fields: `Version`, `Commit`, `Date` — typically set via `-ldflags` at build time.

The current Lumberjack backend provides JSON file output,
8 KiB buffering, and automatic rotation:

- **Max size:** 100 MiB per file
- **Max backups:** 5 compressed files
- **Max age:** 30 days

The transitional backend opens files lazily. Successful logger
construction does not yet guarantee that the configured file can
be opened. Filesystem failures may surface during logging or cleanup.

These backend settings remain fixed until file sink configuration
and integration acceptance are completed.

#### Static Attrs and Build Info

Use `DefaultAttrs` and `Build` to stamp every log line with process-wide context. This is essential in canary and rolling deployments where multiple versions run simultaneously:

```go
var (
    version   string // set via -ldflags "-X main.version=v1.2.3"
    commit    string // set via -ldflags "-X main.commit=$(git rev-parse --short HEAD)"
    buildDate string // set via -ldflags "-X main.date=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
)

// In main() or init():
logger, cleanup, err := logx.New(logx.Config{
    Level:   slog.LevelInfo,
    Console: true,
    DefaultAttrs: []slog.Attr{
        slog.String("service", "order-api"),
        slog.String("env",     "production"),
        slog.String("region",  "eu-west-1"),
    },
    Build: &logx.BuildInfo{
        Version: version,   // set via -ldflags "-X main.version=v1.2.3"
        Commit:  commit,    // set via -ldflags "-X main.commit=$(git rev-parse --short HEAD)"
        Date:    buildDate, // set via -ldflags "-X main.date=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
    },
})
```

Use `-ldflags` to inject build info at compile time:

```BASH
go build -ldflags "-X my/package/build.GitSHA=$(git rev-parse HEAD) -X my/package/build.BuildTime=$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
```

Where `my/package/build.GitSHA` and `my/package/build.BuildTime` are `string` variables in your code in the respective package. In case you initialize the logger in the `main` package, you can set them as `main.GitSHA` and `main.BuildTime`.

If you build with Go 1.20+, you can also use the `debug.ReadBuildInfo` API to read build info from the binary at runtime and populate the `BuildInfo` struct without needing `-ldflags`. See [`examples/build-info`](examples/build-info/main.go) for a runnable example.

If you build with Docker, you can use `ARG` and `--build-arg` to pass build metadata from the Docker build context into your Go binary via `-ldflags`. In Docker builds commit hashes are not available by default, but you can use `git rev-parse` in your build script to capture it and pass it as a build arg or forward it from a GH Action step into the Docker build.

Every log line carries:

```text
service=order-api env=production region=eu-west-1 build.version=v1.2.3 build.commit=abc123 build.date=2024-01-15T10:00:00Z build.go=go1.26.2
```

`build.go` (Go runtime version) is added automatically — no ldflags needed for it.

##### What to Log?

- Runtime environment: `production`, `staging`, `development`
- Host information: `hostname`, `ip_address`, `instance_id`, `OS`, `arch`, `kernel_version`, etc.
- Service name: `order-api`, `user-service`, etc.
- Region: `eu-west-1`, `us-east-1`, etc.
- Timezone: `UTC`, `America/New_York`, etc.
- Node/Container or pod name (for Kubernetes): `node-42`, `pod-abc123`, etc.
- Build info: `build.version`, `build.commit`, `build.date`, `build.go`

##### What to Log - HTTP Requests

- Request ID: `request_id` (generated per request, e.g. via middleware)
- Request duration: `duration_ms` (in milliseconds, e.g. via middleware)
- Request headers: `User-Agent`, `Content-Type`, etc. (be mindful of PII and sensitive data)
- Relevant cookies for the request: `session_id`, `auth_token` (presence), etc. (again, be mindful of PII and sensitive data)
- Number of bytes received in the request body: `request_size_bytes`
- User ID: `user_id` (if authenticated)
- Response headers: `Content-Type`, `Content-Length`, etc. (be mindful of PII and sensitive data)
- Response status code: `status_code` (e.g., 200, 404, 500)
- Number of bytes sent in the response: `response_size_bytes`

> Rule of Thumb: Don´t log everything in every app, add fields as they become useful!

#### Context Helpers

```go
// Store a logger in a context (e.g., in HTTP middleware)
ctx = logx.WithLogger(ctx, logger.With(slog.String("request_id", id)))

// Retrieve the logger anywhere in the call chain
logger := logx.FromContext(ctx) // falls back to slog.Default() if not set
```

#### Cleanup

Always handle the `Cleanup` error explicitly:

```go
defer func() {
    if err := cleanup(); err != nil {
        fmt.Fprintf(os.Stderr, "cleanup failed: %v\n", err)
    }
}()
```

Cleanup releases resources owned by the logger. With the current
file backend, this includes flushing the write buffer and attempting
to close the file even when flushing fails.

Cleanup also reports bounded evidence of historical runtime delivery
failures observed before its per-component diagnostic snapshots.
A non-nil result can therefore indicate an earlier delivery failure
even when all resource release operations succeeded.

The original error causes remain inspectable through `errors.Is`
and `errors.As`.

Repeated and concurrent cleanup calls return the same completed
result. File delivery after closure returns `fs.ErrClosed` at the
handler boundary and cannot reopen the closed backend.

Console output uses the borrowed standard error stream and remains
available after cleanup while that stream remains usable.

Stop and join logging producers before cleanup when a final report
of their attempted deliveries is required. Cleanup does not wait
for all concurrent logger invocations or impose a shutdown timeout.

Successful cleanup does not guarantee power-loss durability.

#### Runtime Diagnostics

Use `logx.NewWithDiagnostics` when applications need to observe
delivery failures during normal operation.

```go
logger, cleanup, diagnostics, err := logx.NewWithDiagnostics(
    logx.Config{
        Console: true,
        File:    "app.log",
    },
)
if err != nil {
    return err
}

logger.Info("service started")

snapshot := diagnostics.Snapshot()

// Export these counters through application-owned observability.
consoleFailures := snapshot.Console.Count
fileFailures := snapshot.File.Count

_ = consoleFailures
_ = fileFailures

// Stop and join logging producers before final cleanup.
return cleanup()
```

Both factories use the same implementation. The existing `New`
signature and `Config` remain unchanged.

Each configured sink exposes:

| Field | Meaning |
| ----- | ------- |
| `Enabled` | Whether the sink was configured at initialization |
| `Count` | Failed handler invocations, saturating at maximum uint64 |
| `First` | First observed non-nil handler error |
| `Last` | Most recently observed non-nil handler error |

The standard `slog.Logger` methods do not return handler errors.
Factory-created handlers retain diagnostic evidence of those
failures. Direct `Handler.Handle` calls still return delivery errors.

Diagnostic snapshots are concurrency-safe value copies of each
sink's state. They are not globally atomic across all sinks.
Error objects are retained by reference and must be treated as
read-only.

Derived loggers share their original sink observation states.
Independent logger instances maintain independent diagnostics.

Successful delivery does not reset historical counters. Diagnostics
remain available after cleanup, and subsequent failures may update
live snapshots without changing the completed cleanup result.

Cleanup includes the first and last observed runtime errors per
sink, or the original error once when only one failure was observed.
Intermediate error identities are not retained.

The counters describe failed handler invocations, not exact lost
record counts or failed physical storage operations. `Enabled`
describes configuration rather than current health or lifecycle.

Applications own diagnostic reporting, health evaluation, and
metrics collection. The library does not automatically retry,
report, or recursively log its observed failures.

Report logging failures through an independent destination.
Do not use individual error messages as metric labels, and avoid
exposing sensitive error details in externally accessible diagnostics.

---

### `errx` — Structured Errors

Structured errors carry diagnostic attributes and may contain stack
information. They implement the native Go error interfaces and
integrate with `log/slog` through `slog.LogValuer`.

When logged using `slog.Any("error", err)`, the diagnostic representation
is nested under the supplied attribute key rather than promoted into
the surrounding log record.

#### Creating Errors

| Function | Description |
| -------- | ----------- |
| `errx.New(msg, args...)` | Create an error with a message, attributes, and captured stack |
| `errx.Wrap(err, msg, args...)` | Add message context and attributes while preserving the original error |
| `errx.With(err, args...)` | Add attributes without changing the original error message |
| `errx.Join(errs...)` | Combine non-nil errors while preserving their order and identity |
| `errx.Attrs(err)` | Extract attributes from the shared linear error context |

`args` accepts alternating key-value pairs and `slog.Attr` values.

`Wrap` and `With` return nil for a nil error. They capture a new
stack only when no existing stack is detected within the inspected
shared linear context.

`Join` returns nil when no non-nil errors are supplied.

```go
// New error
err := errx.New("connection refused", "host", "db.example.com")

// Wrap an upstream error
err = errx.Wrap(err, "purchase failed", "purchase_id", "p-123")

// Attach context without changing the error message
err = errx.With(err, "attempt", 2)
```

Standard `errors.Is` and `errors.As` remain available for inspecting
the underlying error chain.

#### Extracting Attributes

Use `errx.Attrs(err)` to obtain the merged attributes of the shared
linear error context.

```go
attrs := errx.Attrs(err)
logger.LogAttrs(ctx, slog.LevelError, "operation failed", attrs...)
```

Outer attributes take precedence over inner attributes with the
same key. At a multi-error boundary, the aggregate's own attributes
are included, but independent child branches are not merged.

The returned attribute slice is independent of the source slices.
Arbitrary mutable values stored inside attributes are not deeply copied.

Unlike structured error rendering, direct attribute extraction does
not apply the renderer's reserved-key filter or attribute budgets.

#### Collecting Multiple Errors (Batch / Validation)

Use `errx.Join` when you want to log all failures from a batch operation or multi-field validation as **one log event**:

```go
var errs []error
for _, item := range batch {
    if err := process(item); err != nil {
        errs = append(errs, errx.Wrap(err, "item failed", "item_id", item.ID))
    }
}
if joined := errx.Join(errs...); joined != nil {
    logger.Error("batch failed",
        slog.Any("errors", joined),
        slog.Int("failed", len(errs)),
        slog.Int("total", len(batch)),
    )
}
```

`errx.Join` preserves the order and identity of non-nil child errors.
Nested multi-errors retain their structure instead of being flattened.

Each captured child is rendered under its numeric branch key.
Independent branches retain their own attributes, causes, and stack
information. Plain leaf errors without structured diagnostic context
are represented as message strings.

Standard `errors.Is` and `errors.As` traverse the underlying children.

The following example illustrates the indexed structure. Stack
traces and cause fields are omitted for brevity.

```json
{
	"level": "ERROR",
	"msg": "batch failed",
	"failed": 2,
	"total": 10,
	"errors": {
		"0": { "message": "item failed: connection refused", "item_id": "i-1" },
		"1": {
			"message": "item failed: timeout",
			"item_id": "i-5",
			"timeout_ms": 5000
		}
	}
}
```

#### Log Output

Structured rendering merges attributes within each linear error
context. Outer attributes take precedence over inner attributes.
Independent multi-error branches retain separate contexts.

The deepest normalizable stack in a linear context is selected
for rendering. Cause entries within that context do not repeat
the selected stack. Independent branches may each have their
own stack trace.

For the wrapped connection error above, the diagnostic output
has the following illustrative structure:

```json
{
  "time": "...",
  "level": "ERROR",
  "msg": "request failed",
  "request_id": "abc-123",
  "error": {
    "message": "purchase failed: connection refused",
    "purchase_id": "p-123",
    "host": "db.example.com",
    "stack_trace": [
      {
        "function": "example.connect",
        "file": "connection.go",
        "line": 42
      }
    ],
    "cause": {
      "message": "connection refused",
      "host": "db.example.com"
    }
  }
}
```

The example shows the error before the additional `With` enrichment.
Stack frames are abbreviated for illustration.

The keys `message`, `cause`, `stack_trace`, `stack_status`, and
`_errx` are reserved at the structured error-group level.
Conflicting captured user attributes are excluded from that level.
Named user groups retain their own attribute namespace.

If stack information is detected but cannot be normalized,
the renderer emits `stack_status` with the value `unsupported`
when no usable stack is available in that context.

Incomplete diagnostic rendering is indicated by an `_errx` group
at the root of the rendered error representation.

Rendering uses bounded traversal and diagnostic capture. These
limits do not sandbox arbitrary external error implementations
or mutable attribute values.

See [docs/architecture.md](docs/architecture.md) for the rendering contract,
resource limits, and compatibility considerations.

---

### `attr` — Attribute Helpers

```go
// Convert k/v pairs to []slog.Attr (bad keys get !BADKEY prefix)
attrs := attr.Args("user_id", "u-42", "method", "GET")

// Create a named attribute group
group := attr.Group("request",
    slog.String("method", "GET"),
    slog.String("path", "/users"),
)

// Merge multiple []slog.Attr slices; first key wins
merged := attr.Merge(outerAttrs, innerAttrs)
```

## External Stack Providers

`errx.Wrap` and `errx.With` inspect existing stack information
within the shared linear error context before capturing a new stack.

| Priority | Provider | Supported representation |
| -------- | -------- | ------------------------ |
| 1 | `StackFrames() []errx.StackFrame` | Normalized stack frames |
| 2 | `StackTrace() any` | Supported frame or program-counter sequences |
| 3 | Concrete `StackTrace()` return type | Supported sequences discovered through reflection |

Supported stack sequences contain `errx.StackFrame` or `uintptr`
elements. Program counters are normalized using Go runtime frame
information.

Provider detection does not guarantee successful normalization.
An unsupported but present stack can suppress redundant capture
and is represented explicitly when no normalizable stack is selected.

Integration with [`pkg/errors`](https://pkg.go.dev/github.com/pkg/errors)
v0.9.1 has been validated through a dedicated integration test module.

```go
import pkgerrors "github.com/pkg/errors"

func queryFailure() error {
    original := pkgerrors.New("connection refused")

    return errx.Wrap(
        original,
        "failed to fetch user",
        "component", "database",
    )
}
```

The external stack is retained as diagnostic context when it can
be normalized. Independent error branches do not suppress stack
capture for their enclosing shared context.

Compatibility with other external stack providers depends on
their actual method contracts and returned values.
Integration with `cockroachdb/errors` has not been validated.

Stack frames may contain filesystem paths and function names.
Applications are responsible for appropriate log access and
sensitive information handling.

See [`examples/pkg-errors`](examples/pkg-errors/main.go) for a
runnable example and [`integration/pkg-errors`](integration/pkg-errors)
for the integration tests.

---

## Logger propagation strategy

**Within a request, always use `logx.FromContext(ctx)`** in service methods. The context carries the fully-enriched logger added by the middleware chain — including fields like `request_id` and `user_id`. `logx.FromContext` falls back to `slog.Default()` when no logger is in the context, so the same method works safely in background jobs, tests, and CLI tools without any branching.

A service's own injected `*slog.Logger` is for **lifecycle events** that run outside any request: startup, shutdown, cache warmup, scheduled jobs. For any method that accepts a `context.Context`, prefer `logx.FromContext(ctx)`.

```go
type UserService struct {
    logger *slog.Logger  // lifecycle events only
}

func NewUserService(logger *slog.Logger) *UserService {
    return &UserService{
        logger: logger.With(slog.String("component", "user_service")),
    }
}

// Called from a handler → logx.FromContext returns the request-enriched logger.
// Called from a background job → logx.FromContext returns slog.Default().
// No branching needed; the context decides.
func (s *UserService) FetchUsers(ctx context.Context) ([]User, error) {
    logger := logx.FromContext(ctx)
    logger.Debug("querying database")
    // ...
}

// Lifecycle event — no request context available.
func (s *UserService) Warmup() {
    s.logger.Info("warming up cache")
}
```

---

## Examples

- [`examples/basic`](examples/basic/main.go) — logger initialization, text or JSON console output, optional file output, and structured errors
- [`examples/http-service`](examples/http-service/) — request correlation, context logger enrichment, structured errors, safe HTTP responses, and service lifecycle
- [`examples/pkg-errors`](examples/pkg-errors/main.go) — integrating `pkg/errors` with `errx` (standalone module)
- [`examples/attributes`](examples/attributes/main.go) — attribute construction, named groups, merging, and error context extraction
- [`examples/context-logger`](examples/context-logger/main.go) — `logx.WithLogger` / `logx.FromContext` through a call chain without threading a logger argument
- [`examples/multi-error`](examples/multi-error/main.go) — aggregate independent batch failures with shared context and one structured log event
- [`examples/build-info`](examples/build-info/main.go) — `Config.DefaultAttrs` + `Config.Build` for stamping every log line with service identity and build metadata

## Documentation

Browse the [go-logx documentation site](https://danideer.github.io/go-logx/)
for getting started, package guides, architecture, quality and integration
notes. The site source is maintained under `docs/`; GoDoc remains authoritative
for exported API details.

## Development and Validation

Nix provides the canonical development environment with pinned tool versions.

Enter the development environment:

```bash
nix develop --no-update-lock-file
```

Run the complete repository quality gate:

```bash
./scripts/verify-all.sh
```

Alternatively, run all checks directly through Nix:

```bash
nix develop --no-update-lock-file --command ./scripts/verify-all.sh
```

The verification scripts can also be executed individually:

| Quality Gate | Script |
| ------------ | ------ |
| Formatting | [`verify-formatting.sh`](scripts/verify-formatting.sh) |
| Code | [`verify-code.sh`](scripts/verify-code.sh) |
| Tests | [`verify-tests.sh`](scripts/verify-tests.sh) |
| Security | [`verify-security.sh`](scripts/verify-security.sh) |
| Documentation | [`verify-documentation.sh`](scripts/verify-documentation.sh) |
| Infrastructure | [`verify-infrastructure.sh`](scripts/verify-infrastructure.sh) |
| Native platform | [`verify-native.sh`](scripts/verify-native.sh) |

Coverage reports are generated under `dist/coverage/`, including
a function-level summary and an HTML report.

The security quality gate requires access to the Go vulnerability database.
Documentation link validation is offline.

Verification scripts do not intentionally modify source files,
dependency metadata, or flake inputs.

See [AGENTS.md](AGENTS.md) for the repository's engineering standards
and contribution workflow.

See [the documentation site](https://danideer.github.io/go-logx/) for
organized guides, architecture, and qualification records. The authoritative
quality baseline is also available in [docs/quality.md](docs/quality.md).

### Performance Benchmarks

The Nix-pinned development toolchain includes Python 3 for the
repository's benchmark analysis tools.

See [benchmark/README.md](benchmark/README.md) for reproducible
revision comparisons, CPU and allocation profiling, and diagnostic
output comparisons.

Performance measurements are executed explicitly rather than
during routine CI runs.

### Continuous Integration

GitHub Actions uses the same verification scripts as the local
development environment.

| Platform | Architecture | Validation |
| -------- | ------------ | ---------- |
| Linux | AMD64 | Complete Nix quality gate and coverage |
| Linux | ARM64 | Native build, vet, and race tests |
| Windows | AMD64 | Native build, vet, and race tests |
| macOS | ARM64 | Native build, vet, and race tests |

The native verification script requires Go and a compatible C toolchain
for race detection. Native CI toolchain versions are aligned with the
canonical Nix development toolchain.

CI runs on pushes to the main branch, pull requests targeting the main
branch, and manual workflow dispatch. A successful main run also produces a
short-lived Pages artifact; the deployment job rechecks that the revision is
still current. Manually dispatching CI on `main` can publish the documentation
site.

Coverage reports are uploaded from successful canonical Linux quality
gate runs and retained for 14 days.

See the [CI workflow](.github/workflows/ci.yml) for the implementation.

See [docs/architecture.md](docs/architecture.md) for architectural
principles and target behavioral contracts.

## License

This project is licensed under the [MIT License](LICENSE).

Third-party dependencies remain subject to their respective licenses.
