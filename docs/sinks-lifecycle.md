# Sinks and lifecycle

`logx.New` returns `(*logx.Result, error)`. A successful result contains
`Logger`, `Cleanup`, `Diagnostics`, and an optional `File` control handle.
Initialization failure returns a nil result.

## Configure outputs

```go
result, err := logx.New(logx.Config{
    Console: &logx.ConsoleConfig{},
    File: &logx.FileConfig{
        Filename: "app.log",
    },
})
if err != nil {
    return err
}
```

Console and file output have independent levels and source settings.
Console defaults to INFO-level text on borrowed standard error;
file output defaults to INFO-level JSON. Nil output configurations
disable the respective outputs. An empty `Config` is a valid no-op.

The file backend is [go-filesink v0.3.0](https://github.com/DaniDeer/go-filesink/tree/v0.3.0).
It acquires the file eagerly and preserves existing file content for
append. The parent directory must already exist.

Relative filenames are resolved against the working directory at
acquisition. Symbolic links in parent path components and at the active
file are rejected. The logger does not automatically resolve these
links in application-supplied filenames.

Use resolved paths in application-controlled directories. On macOS,
system directory aliases such as /var may require the corresponding
resolved path, such as /private/var.

The application must control directory mutation and be the only file
writer across path aliases. On Windows the path must resolve through
a drive-letter volume.

## Automatic file management

A nil `FileConfig.Policy` selects the following defaults:

| Policy | Default |
| ------ | ------- |
| Active file rotation threshold | 100 MiB |
| Completed archive count | 5 |
| Completed archive age | 30 days |
| Completed archive total bytes | Unlimited |
| Archive compression | Enabled |
| Maintenance interval | 1 minute |
| Buffer payload capacity | 32 KiB |
| Buffer delivery delay | 1 second |

The delivery delay is a scheduling objective, not a deadline.
Rotation is size-based, and a record larger than the threshold can
occupy an entire segment. Retention and compression run during
maintenance. Archive size limits exclude the active file and staging
files. Scheduled maintenance starts after the first interval and
uses a fixed delay between executions.

No manual control calls are needed for normal logging.

## Customize policy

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

Explicit policies are not merged with defaults.
An explicit `&logx.FilePolicy{}` selects direct record delivery
without automatic rotation, retention, compression or scheduled
maintenance. Zero disables each rotation and retention limit.
A zero maintenance interval selects manual maintenance.
A zero buffer delay disables timed delivery; buffered writes can
still drain through capacity pressure or explicit operations.
Negative limits are invalid. Positive buffer delay requires
positive buffer capacity.

The backend always uses record mode for file logging. A partial write
attempts verified rollback of the write unit. If ownership or the
resulting file state cannot be established, the backend fails closed.
This does not guarantee crash-resilient records or power-loss durability.

A buffered write may acknowledge a copy into backend-owned memory
rather than completed file delivery. Buffer payload and boundary
metadata are bounded by backend configuration.

## Optional file controls

When file output is enabled, `result.File` exposes:

| Operation | Behavior |
| --------- | -------- |
| `Flush()` | Request pending buffered delivery without separate synchronization |
| `Sync()` | Deliver pending units and synchronize the active file |
| `Rotate()` | Drain pending units and request explicit rotation |
| `Maintain()` | Request archive maintenance independently of active-file delivery |

Automatic rotation during a drain may synchronize an outgoing segment.
A drain may also rotate before an explicit rotation completes or fails.
`Sync` does not establish archive or directory durability.

Operations return backend errors directly. They do not replace cleanup.
`File` is nil when file output is disabled. A zero-value `FileControl`
and operations after completed cleanup return `fs.ErrClosed`.

## Diagnostics

Every successful result provides a read-only diagnostic handle:

```go
snapshot := result.Diagnostics.Snapshot()
```

| History | Failure domain |
| ------- | -------------- |
| `snapshot.Console.Delivery` | Console handler delivery |
| `snapshot.File.Delivery` | File handler delivery |
| `snapshot.File.BufferedDelivery` | Failed attempts to deliver previously accepted buffered units |
| `snapshot.File.Maintenance` | Failed admitted maintenance executions |

Each history exposes a saturating `Count`, `First` and `Last`.
`Enabled` on the console and file snapshots describes configuration,
not health or lifecycle. Snapshots are safe for concurrent reads
but are not globally atomic across histories. Error objects are
retained by reference and must be treated as immutable.

Standard logger methods do not return handler errors. Direct
`Handler.Handle` calls return them. Backend histories are translated
without duplicate counters. One cause may appear in multiple domains;
counts do not represent exact lost-record totals.

Successful operations do not clear historical counters. Derived
loggers share their original observation state, and independent
factories maintain independent diagnostics. Application code owns
reporting, health assessment and metrics. Report failures through
an independent destination and avoid sensitive error details.

## Cleanup

```go
if err := result.Cleanup(); err != nil {
    fmt.Fprintf(os.Stderr, "logger cleanup: %v\n", err)
}
```

Cleanup delegates closure to the backend, which stops its workers,
attempts final buffered delivery and releases file resources.
There is no separate implicit Flush, Sync or Maintain call in go-logx.

Cleanup aggregates resource release errors and bounded historical
evidence from the four diagnostic histories. Each history contributes
the first and last error, or one error for a single failure. Errors
remain inspectable through `errors.Is` and `errors.As`.

Repeated and concurrent cleanup calls return the same completed result.
File output cannot reopen after cleanup; further file writes return
`fs.ErrClosed` at the handler boundary. Borrowed console output remains
available. Live diagnostic snapshots remain available and can reflect
later failures without changing the completed cleanup result.

Stop and join logging producers before cleanup for a final report of
their attempted deliveries. Cleanup does not wait for all concurrent
logger invocations or impose a shutdown timeout. Successful cleanup
does not guarantee power-loss durability.

## Qualification status

These contracts describe the GLX-06 implementation in development.
Integrated performance and native platform acceptance remain subject
to the [quality record](quality.md). See the [architecture](architecture.md)
for responsibility boundaries and accepted contracts.
