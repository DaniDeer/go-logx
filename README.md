# go-logx

A structured logging library for Go 1.26.2 and later built on the standard `log/slog` package. Provides a logger factory with console and rotating file output, structured errors with automatic attribute extraction, and context-based logger propagation — with no custom logging framework required.

## Installation

The API described here is the GLX-06 development implementation.
Technical integrated qualification is complete.
Final review, merge, and release authorization remain separate gates.

Until the new API is available in a published release, install the
qualified development revision explicitly:

```bash
go get github.com/DaniDeer/go-logx@b4d96cf3fc640a378e1b6ecc10218205cfc23e2c
```

## Quick Start

```go
package main

import (
    "errors"
    "fmt"
    "log/slog"
    "os"

    "github.com/DaniDeer/go-logx/errx"
    "github.com/DaniDeer/go-logx/logx"
)

func main() {
    os.Exit(run())
}

func run() (status int) {
    result, err := logx.New(logx.Config{
        Console: &logx.ConsoleConfig{
            Level:     slog.LevelDebug,
            AddSource: true,
        },
        File: &logx.FileConfig{
            Filename: "app.log",
        },
    })
    if err != nil {
        fmt.Fprintf(os.Stderr, "failed to initialize logger: %v\n", err)
        return 1
    }
    defer func() {
        if err := result.Cleanup(); err != nil {
            fmt.Fprintf(os.Stderr, "failed to clean up logger: %v\n", err)
            status = 1
        }
    }()

    err = errx.Wrap(
        errors.New("database timeout"),
        "purchase failed",
        "purchase_id", "p-123",
        "user_id", "u-42",
    )

    result.Logger.Error("request failed", slog.Any("error", err))
    return 0
}
```

## Packages

### `logx` — Logger Factory

`logx.New(Config)` returns `(*logx.Result, error)`. A successful
result contains a standard `*slog.Logger`, a `Cleanup` function,
a read-only `Diagnostics` handle, and an optional `FileControl` handle
in `File`. Initialization failure returns a nil result.

The logger fans out to all configured outputs. Automatic file management
requires no manual control calls.

#### Config

| Field | Type | Description |
| ----- | ---- | ----------- |
| `Console` | `*ConsoleConfig` | Optional console output to borrowed `os.Stderr` |
| `File` | `*FileConfig` | Optional JSON file output |
| `DefaultAttrs` | `[]slog.Attr` | Static attributes attached to each record |
| `Build` | `*BuildInfo` | Optional build metadata, including the Go runtime version |

Nil output configurations disable their respective outputs.
`Config{}` creates a valid no-op logger.

`ConsoleConfig` provides `Level`, `AddSource`, and `JSON`.
Its zero value selects text output at INFO level without source metadata.
`FileConfig` provides `Filename`, `Level`, `AddSource`, and `Policy`.
File output is always JSON; its default level is INFO and source
metadata is disabled unless requested. The filename is required and
its parent directory must already exist.

Relative filenames are resolved against the working directory at
acquisition. Symbolic links in parent path components and at the active
file are rejected. Use a resolved path within an application-controlled
directory.

`BuildInfo` fields: `Version`, `Commit`, `Date` — typically set via `-ldflags` at build time.

Configuration values and the default attribute slice are captured
during initialization. Arbitrary attribute values and externally
referenced objects are not recursively copied.

#### File Policy

File output delegates storage and lifecycle operations to
[go-filesink v0.3.0](https://github.com/DaniDeer/go-filesink/tree/v0.3.0).
Acquisition is eager; invalid paths or policies can fail initialization.
The application must control directory mutation and ensure exclusive
file writer ownership across path aliases.

A nil `FileConfig.Policy` selects `DefaultFilePolicy()`:

| Policy field | Default |
| ------------ | ------- |
| `Rotation.MaxBytes` | 100 MiB |
| `Retention.MaxBackups` | 5 |
| `Retention.MaxAge` | 30 days |
| `Retention.MaxTotalBytes` | 0 (unlimited) |
| `Compression` | true |
| `Maintenance.Interval` | 1 minute |
| `Buffer.MaxBytes` | 32 KiB |
| `Buffer.MaxDelay` | 1 second |

The backend attempts timed delivery after the oldest pending unit
reaches the configured delay. This is a scheduling objective, not a
delivery deadline. Rotation is size-based; an oversized record can
occupy an entire segment. Retention and compression run during
maintenance, not continuously. Scheduled maintenance starts after
the first interval and uses a fixed delay between executions.

To customize defaults, modify an independent policy value:

```go
policy := logx.DefaultFilePolicy()
policy.Rotation.MaxBytes = 50 * 1024 * 1024
policy.Retention.MaxBackups = 10

config := logx.Config{
    File: &logx.FileConfig{
        Filename: "app.log",
        Policy:   &policy,
    },
}
```

Explicit policies are used as supplied, without merging defaults.
`&logx.FilePolicy{}` selects direct record delivery without automatic
rotation, retention, compression, or scheduled maintenance.
Negative limits are invalid; a positive buffer delay requires a positive
buffer capacity. A zero maintenance interval selects manual maintenance;
a zero buffer delay disables timed delivery.

Each write unit uses the backend's record mode. Partial writes attempt
verified rollback; an unverified file state fails closed. This is not a
crash-recovery or power-loss durability guarantee. Buffered acceptance
means the record was copied into backend-owned memory, not necessarily
delivered to the file.

See [sinks and lifecycle](docs/sinks-lifecycle.md) for operational details.

#### Static Attrs and Build Info

Use `DefaultAttrs` and `Build` to stamp every log line with process-wide context. This is essential in canary and rolling deployments where multiple versions run simultaneously:

```go
var (
    version   string // set via -ldflags "-X main.version=v1.2.3"
    commit    string // set via -ldflags "-X main.commit=$(git rev-parse --short HEAD)"
    buildDate string // set via -ldflags "-X main.buildDate=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
)

// In main() or init():
result, err := logx.New(logx.Config{
    Console: &logx.ConsoleConfig{},
    DefaultAttrs: []slog.Attr{
        slog.String("service", "order-api"),
        slog.String("env",     "production"),
        slog.String("region",  "eu-west-1"),
    },
    Build: &logx.BuildInfo{
        Version: version,   // set via -ldflags "-X main.version=v1.2.3"
        Commit:  commit,    // set via -ldflags "-X main.commit=$(git rev-parse --short HEAD)"
        Date:    buildDate, // set via -ldflags "-X main.buildDate=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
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
    if err := result.Cleanup(); err != nil {
        fmt.Fprintf(os.Stderr, "cleanup failed: %v\n", err)
    }
}()
```

Cleanup releases logger-owned resources by delegating file closure to
go-filesink. The backend stops its workers, attempts final buffered
delivery and releases its file resources. Cleanup does not separately
invoke Flush, Sync, or Maintain.

Cleanup aggregates resource release errors and bounded historical evidence
from console delivery, file delivery, buffered file delivery, and file
maintenance. The original error causes remain inspectable through
`errors.Is` and `errors.As`.

Repeated and concurrent cleanup calls return the same completed result.
File delivery and file controls after closure return `fs.ErrClosed`
at their respective boundaries. Console output remains available while
the borrowed standard error stream remains usable.

Stop and join logging producers before cleanup when a final report of
their attempted deliveries is required. Cleanup does not wait for all
concurrent logger invocations or impose a shutdown timeout.
Successful cleanup does not guarantee power-loss durability.

#### Runtime Diagnostics

Every successful factory result includes a diagnostic handle.
The standard `slog.Logger` convenience methods do not return handler
errors, but factory-created handlers retain bounded failure evidence.
Direct `Handler.Handle` calls still return delivery errors.

```go
snapshot := result.Diagnostics.Snapshot()

// Export counters through application-owned observability.
consoleFailures := snapshot.Console.Delivery.Count
fileFailures := snapshot.File.Delivery.Count
bufferedFailures := snapshot.File.BufferedDelivery.Count
maintenanceFailures := snapshot.File.Maintenance.Count

_, _, _, _ = consoleFailures, fileFailures, bufferedFailures, maintenanceFailures
```

| History | Observes |
| ------- | -------- |
| `Console.Delivery` | Failed console handler invocations |
| `File.Delivery` | Failed file handler invocations |
| `File.BufferedDelivery` | Failed attempts to deliver previously accepted buffered units |
| `File.Maintenance` | Failed admitted maintenance executions |

Each history exposes a saturating `Count`, the `First` error, and the
`Last` error. `Console.Enabled` and `File.Enabled` describe configuration,
not health or lifecycle. Snapshots are concurrency-safe value copies,
not globally atomic across all histories. Retained error objects must
be treated as immutable.

Derived loggers share observation state; independent factories do not.
Successful operations do not reset historical counters. Diagnostics
remain available after cleanup; later failures may update live snapshots
without changing the completed cleanup result.

Cleanup retains the first and last error per history, or a single error
once when only one failure was observed. Intermediate error identities
are not retained. The same cause may appear in multiple domains;
counts are not exact lost-record counts.

Applications own diagnostic reporting, health evaluation and metrics.
go-logx does not automatically retry, export or recursively log failures.
Report failures through an independent destination; avoid sensitive
error details and individual error messages as metric labels.

#### Optional File Control

Normal logging requires no manual file operations. When file output is
enabled, `result.File` provides explicit operations for exceptional needs:

| Method | Purpose |
| ------ | ------- |
| `Flush()` | Deliver pending buffered records |
| `Sync()` | Deliver pending records and synchronize the active file |
| `Rotate()` | Drain pending records and request explicit rotation |
| `Maintain()` | Request archive maintenance |

Each operation returns its backend error directly. `File` is nil when file
output is disabled. A zero-value `FileControl` and operations after
completed cleanup return `fs.ErrClosed`.

`Flush` does not request a separate synchronization operation (automatic
rotation may synchronize the outgoing segment). `Sync` does not establish
archive or directory durability. `Rotate` may trigger automatic rotation
while draining before the explicit rotation is attempted. Maintenance is
independent of active-file delivery.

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
