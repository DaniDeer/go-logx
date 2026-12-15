# Architecture

## Purpose

go-logx provides lightweight, composable building blocks for
structured logging, structured errors, and attribute processing.

The library extends native Go capabilities rather than replacing
standard logging or error handling with a proprietary framework.

This document defines architectural principles and target behavioral
contracts. Target contracts are not necessarily implemented yet.

See [the quality and qualification baseline](quality.md) for known implementation gaps and
release acceptance criteria.

## Architectural Principles

| ID | Principle | Contract |
| -- | --------- | -------- |
| ARC-01 | Standard Library First | Prefer native Go capabilities over custom abstractions. |
| ARC-02 | Native slog Compatibility | Preserve interoperability with log/slog. |
| ARC-03 | Native Error Compatibility | Preserve standard Go error semantics. |
| ARC-04 | Independent Package Consumption | Keep public packages independently usable. |
| ARC-05 | Explicit Resource Ownership | Define ownership of resources and mutable data. |
| ARC-06 | Concurrency Safety | Support concurrent use where required by public contracts. |
| ARC-07 | Explicit Lifecycle Management | Make initialization and cleanup explicit. |
| ARC-08 | Predictable Attribute Semantics | Define deterministic attribute processing and precedence. |
| ARC-09 | Security and Privacy | Avoid unintended disclosure and unbounded resource consumption. |
| ARC-10 | Minimal Dependencies | Introduce external dependencies only when justified. |
| ARC-11 | No Implicit Infrastructure | Do not start background services or exporters implicitly. |
| ARC-12 | Public API Compatibility | Assess compatibility before changing public APIs or output schemas. |
| ARC-13 | Idiomatic Go Error Handling | Treat errors as values and preserve explicit control flow. |

## Package Architecture

The library consists of three public packages and five internal
implementation packages.

| Package | Responsibility |
| ------- | -------------- |
| attr | Structured attribute processing |
| errx | Structured error creation, enrichment, and representation |
| logx | Logger construction, handler composition, and lifecycle |
| internal/dedup | Internal attribute deduplication |
| internal/console | Handler construction for borrowed output streams |
| internal/filesink | Backend isolation and managed file lifecycle |
| internal/lifecycle | Ownership registration and resource release |
| internal/observation | Bounded runtime failure observation |

The dependency direction is:

- errx depends on attr.
- attr depends on internal/dedup.
- logx is independent of errx and attr.
- logx composes console, filesink, lifecycle, and observation.
- Those four internal components do not depend on one another.
- Third-party file backend imports are confined to the backend adapter.
- All public packages build on the Go standard library.
- File rotation currently uses lumberjack.v2 as a transitional dependency.
- The approved target architecture delegates file output, rotation, retention,
  compression, and filesystem resource management to the independent
  [go-filesink](https://github.com/DaniDeer/go-filesink) library.
- go-logx remains responsible for structured logging, logger construction,
  handler composition, context propagation, and structured errors.
- The file sink integration must preserve explicit initialization errors,
  deterministic cleanup, data integrity, and observable runtime failures.
- Migration to go-filesink is tracked under GLX-06 and is required before
  release acceptance.

Preserve the independence of errx and logx. Applications must be
able to use structured errors without adopting the logger factory.

```mermaid
flowchart LR
    App[Application] --> Logger[*slog.Logger]
    Logger --> Compose[logx handler composition]
    Compose --> Console[internal/console]
    Compose --> File[internal/filesink]
    Compose --> Observe[internal/observation]
    Compose --> Lifecycle[internal/lifecycle]
    Errors[errx structured errors] --> Attrs[attr helpers]
    Errors -. values are passed through slog .-> Logger
    File --> Lumberjack[Lumberjack adapter, current]
    File -. approved future GLX-06 target .-> Filesink[go-filesink]
```

The dashed go-filesink edge is a target boundary, not an implemented
integration. Applications still receive and use the standard logger API.

Integration between structured errors and logging should primarily
use native interfaces such as error and slog.LogValuer.

## Idiomatic Go Error Handling

Errors are values, not exceptions.

Structured errors must support explicit Go error handling rather
than introduce alternative control-flow mechanisms.

An application should handle an error locally when meaningful
recovery or another appropriate response is possible.

When local handling is not possible, return the error to the caller.
Add context only when it provides useful information that is not
already available.

Logging should occur at the appropriate responsibility boundary.
Returning an error does not imply that it must also be logged.

Avoid wrapping and logging the same failure at every application
layer. Distinct operational events may still justify separate logs.

The errx package must not:

- Log errors automatically.
- Replace explicit error checks with exception-like mechanisms.
- Require applications to wrap every error.
- Require structured errors in place of standard Go errors.
- Duplicate stack traces unnecessarily.
- Introduce implicit retries, recovery, or termination.

Applications remain responsible for deciding whether to recover,
propagate, report, or terminate an operation.

## Attribute Contracts

### Argument Processing

Args follows native slog argument-processing semantics for mixed
slog attributes and key/value pairs.

Malformed arguments are represented by an attribute with the key
`!BADKEY` and the original argument as its value.

Compatibility is validated against the native slog record boundary.
Args does not perform deduplication or resolve LogValuer values.

### Groups and Merging

Groups use native slog group values. Group construction preserves
the supplied attribute structure and does not perform deduplication.

Attribute merging follows these contracts:

- Preserve input order and first-wins precedence for duplicate keys.
- Treat named, non-empty groups as atomic attributes.
- Do not recursively merge the contents of named groups.
- Process unnamed groups inline at the current deduplication level.
- Recursively process nested unnamed groups at that same level.
- Ignore directly empty groups without reserving their keys.
- Treat empty keys on ordinary attributes as regular keys.
- Preserve all input slices without modification.
- Return an independently owned outer attribute slice.
- Do not deeply copy arbitrary values or resolve LogValuer values.

Deduplication operates on the supplied attribute representation,
not on dynamically resolved or fully rendered log output.

Merge processes input slices directly using shared deduplication
state without constructing an intermediate combined slice.

## Structured Error Contracts

### Creation and Enrichment

`errx.New` creates a structured error with a message, attributes,
and captured stack information.

`errx.Wrap` adds message context and optional structured attributes
while preserving the underlying error for native Go error inspection.

`errx.With` adds structured attributes without changing the
underlying error message.

`Wrap` and `With` return nil when given a nil error interface.

Enrichment creates independent error wrappers and must not mutate
existing error objects.

The internal construction origin distinguishes creation, wrapping,
and enrichment for diagnostic rendering without changing native
error composition.

### Error Compatibility

Structured errors support native Go error inspection through:

- `errors.Is`
- `errors.As`
- `Unwrap() error`
- `Unwrap() []error`, where applicable

`Join` combines independent non-nil errors and returns nil when
no non-nil errors are supplied.

It preserves the order and identity of its retained children.
Nested multi-error structures are preserved rather than flattened.

Diagnostic rendering is independent of native error inspection.
Rendering decisions do not rewrite the underlying error tree.

The renderer's resource limits do not apply to native `Error()`,
`errors.Is`, `errors.As`, or external error implementations.

A typed-nil error interface is not equivalent to a nil interface.
The renderer handles typed-nil nodes explicitly, but native error
methods retain their original semantics.

### Error Tree Traversal

Internal error inspection recognizes both linear and multi-error
unwrap interfaces.

A multi-error node establishes a boundary between its shared
diagnostic context and independent child branches.

Traversal uses bounded depth, node count, and edge count.
Nil child slots may consume edge budget without producing nodes.

Comparable errors are tracked along the active traversal path
to detect cycles. Shared children appearing in independent
branches remain independently traversable.

Non-comparable errors remain subject to the traversal budgets
even when identity-based cycle detection is unavailable.

The renderer first captures a bounded structural snapshot.
Diagnostic evaluation and representation operate on this snapshot
rather than repeatedly invoking native unwrap methods.

The snapshot is local to the rendering operation. No global
error-tree cache or shared mutable rendering state is maintained.

### Attribute Ownership

Linear error contexts use outermost attribute precedence.
The first occurrence of a key wins according to `attr.Merge`.

The shared linear context includes the attributes of the first
multi-error boundary but excludes its independent children.

`errx.Attrs` extracts this shared context without applying the
structured renderer's reserved-key or attribute capture limits.

`Error.Attrs`, `Error.StackFrames`, `Error.StackTrace`, and
`MultiError.Unwrap` return defensive copies of their slices.

Enrichment and composition preserve the independence of
caller-owned input slices.

During rendering, attribute group structures are captured within
the diagnostic budgets before context selection and merging.

Unnamed attribute groups are inlined by the merge operation.
Non-empty named groups are treated as atomic values for merging.

Arbitrary mutable values stored inside attributes are not
implicitly deep-copied. Defensive slice ownership does not imply
transitive immutability or synchronization of external objects.

Concurrent inspection and enrichment of shared errx error objects
are supported when the underlying errors and contained values
are themselves safe for concurrent access.

### Stack Traces

Stack traces are diagnostic information rather than a requirement
for error propagation.

`New` captures stack information at creation.

`Wrap` and `With` inspect the existing shared linear context
before deciding whether additional stack capture is necessary.

Independent child branches do not suppress stack capture for
their enclosing shared context.

Stack presence and successful normalization are distinct concepts.
A detected but unsupported external stack can suppress redundant
capture even when its frames cannot be rendered.

External stack inspection supports the following provider forms:

| Priority | Provider |
| -------- | -------- |
| 1 | `StackFrames() []StackFrame` |
| 2 | `StackTrace() any` |
| 3 | Compatible concrete `StackTrace()` methods through reflection |

Reflective inspection requires a non-variadic method with no
arguments and exactly one return value.

Supported stack sequences contain normalized `StackFrame` values
or program counters represented by `uintptr`, including compatible
named sequence types.

Program counters are normalized using Go runtime frame information.

Stack selection prefers the deepest normalizable stack within
the shared linear error context.

An unsupported stack does not replace an already selected
normalizable stack.

A selected stack is rendered once at the beginning of each
independent linear diagnostic context. Linear cause entries do
not repeat that context's stack.

Independent branches can each provide their own stack information.

`Error.StackFrames` and `Error.StackTrace` expose defensive copies
of the frames captured by that error object, not the selected
stack of an entire error tree.

Avoiding redundant capture does not guarantee a single
stack-related memory allocation.

Stack frame file paths and function names may disclose sensitive
build or filesystem information. Applications must account for
this when configuring diagnostic output and log access.

### Structured Representation

Structured errors integrate with logging through `slog.LogValuer`
without requiring a specific logger implementation.

Rendering consists of three logical stages:

1. Capture the bounded error-tree structure.
2. Evaluate and capture diagnostic information.
3. Render the captured nodes using branch-local contexts.

Diagnostic providers are evaluated during capture rather than
repeatedly during context selection and cause rendering.

A linear structured error may contain the following fields:

| Field | Meaning |
| ----- | ------- |
| `message` | Captured diagnostic error message |
| User attributes | Merged attributes of the shared linear context |
| `stack_trace` | Selected normalized stack frames |
| `stack_status` | Unsupported stack information |
| `cause` | Nested diagnostic cause |
| `_errx` | Root-level incomplete rendering diagnostics |

The renderer distinguishes native creation, wrapping, and
enrichment operations when selecting diagnostic causes.

Creation does not introduce a redundant diagnostic cause for
its internal message error.

Wrapping omits the technical message wrapper when selecting
the original diagnostic cause.

Enrichment preserves the underlying error as its diagnostic cause.

Plain leaf errors without structured diagnostic context may be
represented as string values instead of groups.

Multi-error rendering preserves captured numeric branch indices
and nested aggregate structure.

An aggregate's shared user attributes, when rendered, are placed
under a separate `attrs` group rather than mixed with numeric
child keys.

Independent child branches are rendered with independent contexts.

The keys `message`, `cause`, `stack_trace`, `stack_status`,
and `_errx` are reserved at the structured error-group level.

Conflicting captured user attributes are excluded from that level.
Named user groups retain their own namespace and are not recursively
filtered for reserved diagnostic field names.

Reserved-key filtering does not alter the original error attributes
or the result of direct attribute extraction.

A present but non-normalizable stack is represented by
`stack_status: unsupported` when no usable stack is selected.

Typed-nil error nodes render with the message `[typed nil error]`.
Their diagnostic provider methods are not invoked by the renderer.

Unavailable captured error context is represented by the message
`[error context unavailable]`.

### Diagnostic Resource Bounds

The following limits apply to the current implementation:

| Resource | Limit | Scope |
| -------- | ----- | ----- |
| Traversal depth | 64 | Native traversal levels, including the root |
| Traversal nodes | 256 | Visited nodes per traversal |
| Traversal edges | 256 | Followed or considered child edges |
| Message bytes | 4096 | Each captured diagnostic message |
| Attributes per node | 64 | Captured attribute entries, including groups |
| Total attributes | 1024 | Captured entries per rendering operation |
| Attribute group depth | 16 | Nested non-empty group levels |
| Selected stack frames | 32 | Each normalized or selected stack |

The root has traversal depth zero. Traversal stops before
visiting a node at depth 64.

Attribute budgets include group containers as well as their
captured children.

Diagnostic message truncation preserves UTF-8 character boundaries
for valid UTF-8 input. It does not repair malformed input.

Renderer allocations derived from captured attribute counts must
remain bounded by the applicable diagnostic budgets.

The renderer may repeat captured messages and merged attributes
in nested diagnostic causes. Capture limits are therefore not
equivalent to limits on the total serialized output size.

The stack frame limit applies to normalized or selected diagnostic
stacks. It does not define an exact allocation count for capture
or a universal limit on external provider return values.

Direct attribute extraction uses bounded error-tree traversal
but does not apply the renderer's attribute capture budgets.

These are implementation limits rather than configurable public
API parameters or universal process resource guarantees.

### Incomplete Rendering Diagnostics

The renderer exposes incomplete structural traversal or bounded
diagnostic capture using a root-level `_errx` group.

The diagnostic group contains:

| Field | Meaning |
| ----- | ------- |
| `truncated` | Rendering encountered an incomplete capture condition |
| `depth_limited` | Traversal depth budget was reached |
| `node_limited` | Traversal node budget was reached |
| `edge_limited` | Traversal edge budget was reached |
| `cycles` | Detected traversal cycles |
| `stopped` | Traversal visitor requested termination |
| `message_limited` | Diagnostic message capture was limited |
| `attribute_limited` | Attribute count or group depth was limited |

The group is omitted when none of the tracked incomplete rendering
conditions occurred.

The flags describe capture and traversal conditions. They do not
identify every omitted value or guarantee that all diagnostic
information could be obtained from external providers.

The stack frame limit and unsupported stack status are distinct
from the tracked incomplete rendering conditions.

### Trust Boundaries

Bounded rendering controls library-owned traversal, capture,
normalization, and representation.

It is not a sandbox for arbitrary third-party error implementations.

External `Error`, `Unwrap`, `Attrs`, `StackFrames`, and `StackTrace`
methods may execute arbitrary code, allocate memory, block,
or panic.

Reflective stack inspection validates supported method signatures
and returned representations but does not make provider execution
intrinsically safe.

The renderer does not automatically delegate error-tree node
representation to arbitrary external `slog.LogValuer` or JSON
marshaler implementations.

This restriction does not extend to arbitrary values stored
inside user attributes. Such values may subsequently be resolved
or serialized by the selected logging handler.

In particular, dynamic attribute values may introduce additional
groups, nested errors, computation, or serialized data outside
the original renderer's capture budgets.

Reserved-key filtering applies to captured static attribute keys.
It does not guarantee universal JSON key uniqueness after dynamic
attribute resolution or inside arbitrary named user groups.

The renderer does not establish a universal upper bound on
serialized bytes, execution time, or total process memory.

Concurrent use depends on the thread safety of underlying errors,
external providers, and mutable attribute values.

Consumers remain responsible for avoiding sensitive diagnostic
payloads and applying appropriate logging access controls.

### Rendering Compatibility

The bounded branch-aware renderer preserves public Go function
signatures and native error composition while intentionally
changing aspects of the diagnostic representation.

The following changes must be considered by consumers migrating
from the previous renderer:

| Area | Compatibility consideration |
| ---- | --------------------------- |
| Plain multi-error children | Rendered as message strings rather than arbitrary error values |
| External structured errors | Foreign LogValuer and JSON marshaler output is not automatically delegated |
| Nested aggregates | Captured branches retain independent structured contexts |
| Enrichment | The underlying error is retained as a diagnostic cause |
| Reserved fields | Captured conflicting user keys are excluded from the error-group level |
| External stacks | Supported stacks are normalized; unsupported presence is represented explicitly |
| Typed-nil nodes | A diagnostic message replaces provider evaluation during rendering |
| Incomplete capture | Root-level diagnostics expose tracked truncation conditions |

External aggregate messages may be reconstructed from captured
child messages using newline separators rather than preserving
a custom aggregate's exact `Error()` representation.

Native `MultiError` diagnostic messages use semicolon-space
separators.

These diagnostic decisions do not change the native error
identity or underlying unwrap relationships.

Public inspection helpers and diagnostic rendering have different
contracts. Unchanged public signatures do not imply that every
previous diagnostic behavior remains unchanged.

Integration with `pkg/errors` v0.9.1 has been validated through
a dedicated integration test module.

Compatibility with other external providers is conditional on
their supported method signatures and return values.
Integration with `cockroachdb/errors` has not been validated.

Changes to the diagnostic schema, resource limits, provider
handling, or stack selection policy require an explicit
compatibility assessment and relevant regression tests.

## Logging Contracts

### Logger Construction

The logger factory returns a native slog.Logger, an explicit cleanup
function, and an initialization error.

NewWithDiagnostics additionally returns a read-only diagnostic
handle. Both public factories use the same internal implementation.

Configuration and resource acquisition failures must be reported
to the caller.

Applications must not require a proprietary logger type.

Static attributes and build metadata must remain predictable
throughout the logger lifecycle.

### Handler Composition

MultiHandler combines native slog handlers.

Its target behavior is:

- Enabled reports whether at least one child handler is enabled.
- Handle evaluates each child's individual Enabled result.
- Disabled child handlers do not receive the record.
- Each enabled child receives an independently cloned record.
- Handler errors do not prevent delivery to other enabled children.
- Errors from child handlers are aggregated.
- Constructor input slices are defensively copied.
- Nil handler interfaces are ignored during construction.
- Non-nil interfaces must contain valid handler implementations.
- Empty handler collections and the zero value are valid no-op handlers.
- Each child receives an independent attribute slice during WithAttrs.
- Empty attribute slices and empty group names leave the handler unchanged.
- WithAttrs and WithGroup preserve native slog semantics.
- Derived handlers do not mutate their parent handler.
- Concurrent use follows the slog.Handler contract.

Record cloning does not imply deep-copying arbitrary attribute
values.

Child handlers remain responsible for their own concurrency safety.

### Context Integration

Context-based logger propagation is optional.

WithLogger derives a context containing the supplied logger while
preserving cancellation, deadlines, and unrelated context values.

FromContext returns the stored non-nil logger or falls back to the
current standard slog default logger.

A stored nil logger shadows an earlier logger and causes the
default fallback. Parent contexts remain unchanged.

Both functions require a non-nil context.

The library must not modify the global default logger implicitly.
Context propagation does not acquire ownership of logger resources
or extend their lifecycle.

### Resource Lifecycle

Logger initialization, active use, and cleanup have explicit
resource ownership boundaries.

Cleanup must coordinate with concurrent writes and derived loggers
sharing the same managed resources.

Cleanup should:

- Flush pending buffered output.
- Attempt to close every owned resource.
- Aggregate cleanup failures.
- Support repeated calls with defined behavior.

Caller-owned resources must not be closed implicitly.

Managed file output is permanently closed after cleanup.
Subsequent writes return fs.ErrClosed without reopening the backend.
Borrowed console output remains available.

Cleanup reports bounded historical runtime delivery failures in
addition to resource release failures. This is an intentional
behavioral extension of the unchanged Cleanup signature.

## Operational Boundaries

The core library must not implicitly provide network listeners,
telemetry exporters, remote log delivery, or unbounded asynchronous
queues.

Optional integrations must preserve independent package consumption
and require explicit configuration.

Managed file rotation and any future buffering workers must have
defined resource limits and lifecycle behavior.

## Internal File Sink Architecture

GLX-06 introduces a dependency-independent internal file sink
boundary before migrating the production backend.

### Design Decisions

| ID | Decision |
| -- | -------- |
| FS-D01 | Third-party file sink dependencies are isolated behind internal adapters. |
| FS-D02 | The minimal backend contract composes io.Writer and io.Closer. |
| FS-D03 | Backend acquisition is injectable per factory invocation without mutable globals. |
| FS-D04 | Internal configuration is independent of third-party configuration types. |
| FS-D05 | Each acquired sink has one responsible resource owner. |
| FS-D06 | Writes and cleanup are synchronized at the managed sink boundary. |
| FS-D07 | Cleanup is idempotent and preserves its final error result. |
| FS-D08 | Test-only fakes provide deterministic fault injection. |
| FS-D09 | Third-party backend types are excluded from the public API. |
| FS-D10 | Maintenance and durability guarantees require explicit policy decisions. |

### Component Responsibilities

The public logger factory owns configuration translation, handler
assembly, static enrichment, and application-level resource ownership.

The internal file sink component owns backend acquisition, managed
lifecycle, write synchronization, and cleanup error observation.

Backend adapters translate configuration and implement the required
write and close operations using the selected dependency.

The existing Lumberjack integration remains the production backend
until the go-filesink migration is accepted.

Buffering is a backend implementation choice, not a mandatory layer
of the dependency-independent managed sink.

The managed sink does not duplicate rotation, retention, compression,
archive recovery, or filesystem ownership logic.

### Testability

Backend acquisition must support instance-local injection.

Test fakes remain in test code and provide deterministic acquisition,
write, partial-write, and close failures.

Channel barriers and synchronized test state establish controlled
operation boundaries.

Mutex-sensitive integrated lifecycle tests additionally use a
bounded real-time observation window to detect premature cleanup.
A caller reaching the invocation boundary does not prove that it
has acquired or attempted to acquire a particular mutex.

Such negative assertions are stress-test evidence, not deterministic
proofs covering every possible scheduler interleaving.

Do not use synctest.Wait to await mutex-blocked goroutines while
their progress depends on the test releasing an active operation.

No mocking framework or additional production dependency is required.

### Lifecycle Targets

The existing public New signature and Cleanup type are preserved.

An empty configuration continues to produce a valid disabled logger.

Acquisition failures must not return a partially initialized logger.
Resources acquired before a failure must be released.

Cleanup must attempt all owned resource releases, including closing
a backend when buffered delivery fails.

Multiple cleanup errors must remain inspectable through errors.Join.

Concurrent cleanup calls must observe the same completed result.

After closure, managed file sink writes must not reopen the backend.
They return zero accepted bytes and fs.ErrClosed.

Console output is independent of file sink ownership and remains
available after file sink cleanup.

### Integration Boundaries

Lumberjack currently acquires its active file lazily. The adapter
extraction does not attempt to emulate eager filesystem acquisition.

Actual acquisition failure guarantees require validation with
the replacement backend.

The standard slog.Logger methods do not return handler errors to
their callers. Factory-created handlers implement the explicit
runtime failure observation contract described below.

The go-filesink backend exposes explicit synchronous maintenance.
Configuring a retention policy alone does not enforce that policy.
Migration must define maintenance scheduling and failure handling
without silently weakening existing consumer expectations.

A successful cleanup does not by itself establish power-loss
durability.

The internal acquisition boundary, managed lifecycle, dependency
isolation, and transitional adapter have passed local regression
and concurrency acceptance.

Actual replacement-backend acquisition, rotation, retention,
compression, maintenance, and native platform acceptance remain
part of the unfinished GLX-06 integration scope.

## Internal Lifecycle Architecture

GLX-06 establishes a shared internal lifecycle pattern for
resource-owning logger components.

The lifecycle package remains internal to go-logx. It introduces
no external dependency or independently deployed infrastructure.

### Lifecycle Design Decisions

| ID | Decision |
| -- | -------- |
| LC-D01 | Owned and borrowed resources have explicit ownership boundaries. |
| LC-D02 | Ownership transfers only after successful cleanup registration. |
| LC-D03 | Owned resources are released in reverse acquisition order. |
| LC-D04 | Cleanup attempts every registered release despite individual errors. |
| LC-D05 | Cleanup errors are aggregated using errors.Join. |
| LC-D06 | Each registered cleanup action is executed exactly once. |
| LC-D07 | The completed cleanup result is retained for subsequent calls. |
| LC-D08 | Registration and cleanup state transitions are concurrency-safe. |
| LC-D09 | Failed initialization releases previously acquired resources. |
| LC-D10 | Lifecycle management introduces no globals or background workers. |
| LC-D11 | Cleanup callbacks execute outside the lifecycle manager mutex. |
| LC-D12 | Cleanup callbacks must not recursively close the same manager. |

### Component Boundaries

The public logger factory translates configuration, assembles
handlers, and registers cleanup actions for owned resources.

The internal lifecycle manager coordinates resource release and
initialization rollback. It is not involved in log record delivery.

The internal console component uses borrowed writers.
Process-owned standard streams must not be closed by logger cleanup.

The internal file sink component owns backend-specific operations,
write synchronization, and its terminal close state.

The lifecycle manager does not replace component-specific
synchronization or delivery contracts.

Future network sinks and telemetry integrations can participate
through explicit cleanup registration when implemented.

No additional network sink is introduced by this architecture.

### Ownership Transfer

A successful component acquisition transfers ownership to its caller.

Successful cleanup registration transfers release responsibility
to the lifecycle manager.

If registration fails, ownership remains with the registering caller.
The caller must release the unregistered resource and preserve any
resulting cleanup error.

Each registration represents one independent cleanup responsibility.
The manager does not infer resource identity or deduplicate callbacks.

Nil cleanup callbacks are rejected. Borrowed resources do not require
cleanup registration.

### Lifecycle States

The zero value of the lifecycle manager is open and ready for use.

The open state accepts new cleanup registrations.

The first close operation transitions the manager to closing and
detaches its registered callbacks.

Registration is rejected once closing has started.

Callbacks execute in reverse registration order outside the manager
mutex. Other close callers wait for completion of the same cleanup
operation.

After all callbacks return, the aggregated result is stored and
the manager transitions permanently to closed.

Repeated close operations return the stored result without invoking
callbacks again.

The manager must not be copied after first use.

### Failure and Concurrency Boundaries

Initialization failures retain their original error cause and
aggregate errors encountered during rollback.

Cleanup callbacks are required to return normally. Panic recovery
is not part of the lifecycle manager contract.

Callbacks must not close their own manager recursively or wait on
another operation that depends on the same cleanup completing.

The lifecycle manager introduces no implicit timeout or cancellation.
A blocked cleanup callback can delay cleanup completion.

Component-specific synchronization remains responsible for coordinating
active operations with resource release.

The lifecycle manager and its factory integration have passed
local regression, failure-injection, and concurrent lifecycle
acceptance. Native acceptance of the new revision remains pending.

## Internal Observation Architecture

GLX-06 establishes failure observation as a shared internal
architecture pattern for logging components.

The observation package remains internal to go-logx and independent
of concrete output backends and resource lifecycle management.

The standard slog.Logger methods do not return handler errors.
Observation preserves diagnostic evidence of failed handler calls
without requiring applications to replace normal logger usage with
direct handler invocation.

### Observation Design Decisions

| ID | Decision |
| -- | -------- |
| OBS-D01 | Runtime error observation occurs at the handler boundary. |
| OBS-D02 | Each observed output component has independent error state. |
| OBS-D03 | Observation state is instance-local without global registries. |
| OBS-D04 | Observation preserves the original handler error result. |
| OBS-D05 | State retains an error count, first error, and last error. |
| OBS-D06 | Error counters saturate instead of overflowing. |
| OBS-D07 | State updates and diagnostic snapshots are concurrency-safe. |
| OBS-D08 | Derived handlers share their originating observation state. |
| OBS-D09 | Observation does not retry failed delivery operations. |
| OBS-D10 | Observation does not recursively log its own failures. |
| OBS-D11 | Observation introduces no implicit callbacks or workers. |
| OBS-D12 | Applications can explicitly obtain diagnostic snapshots. |
| OBS-D13 | Runtime delivery errors and resource cleanup errors remain distinguishable. |
| OBS-D14 | The completed cleanup result is finalized once and remains unchanged. |
| OBS-D15 | Subsequent diagnostic observations cannot alter completed cleanup results. |
| OBS-D16 | Successful handler calls do not require an observation-state update or lock. |

### Component Boundaries

The observation component wraps existing slog handlers.

It delegates filtering, record processing, attribute attachment,
and group construction to the underlying handler.

It records non-nil errors returned by handler calls and returns
the original error to the caller.

Observation does not change record content, delivery ordering,
handler configuration, or backend ownership.

The logger factory creates observation state for each configured
output component and shares that state with diagnostic access.

The MultiHandler remains responsible for dispatch and aggregation
of errors returned by its child handlers.

The lifecycle manager remains responsible for registered cleanup
actions. It does not depend on the observation package.

Concrete backends retain responsibility for their own delivery,
buffering, rotation, maintenance, and resource release semantics.

### Bounded Observation State

An observation state retains:

- A saturating unsigned 64-bit error count.
- The first observed non-nil error.
- The most recently observed non-nil error.

A successful handler invocation does not clear historical errors.

The counter describes failed observed handler invocations.
It does not represent an exact count of lost records, lost bytes,
or failed physical storage operations.

The retained error references remain bounded independently of
the number of observed failures.

This is not an absolute memory bound on externally supplied
error objects or the data they may reference.

Concurrent observations are ordered by their state updates.
First and last refer to observation order, not necessarily
the start or completion order of underlying handler calls.

Observation does not format error messages, resolve attributes,
or invoke application callbacks while recording state.

### Derived Handlers

Handlers derived through WithAttrs or WithGroup preserve the
underlying handler semantics and share the originating state.

Independent logger factories create independent state.

Observation does not provide additional synchronization for
underlying handler operations beyond protecting its own state.

The wrapped handler remains responsible for satisfying the
concurrency requirements of the slog.Handler contract.

### Diagnostic Access

Applications can explicitly inspect per-component snapshots
during normal operation and after resource cleanup.

Snapshot retrieval does not reset counters or discard errors.

Snapshots are value copies of observation state. Retained error
objects are not recursively copied or made immutable.

Applications must treat returned error objects as read-only.

The existing New, Config, and Cleanup signatures are preserved.

NewWithDiagnostics returns a Diagnostics handle exposing
DiagnosticSnapshot and SinkDiagnostics values through Snapshot.

Each component snapshot reports its original configuration state,
a saturating error count, and first and last observed errors.

The public API does not expose internal observation types.
Enabled does not describe current health or resource lifecycle.

Diagnostic access must not require global registries, implicit
network services, or background telemetry exporters.

### Cleanup Integration

Runtime error evidence and resource release errors represent
different failure phases.

The logger factory coordinates cleanup of owned resources and
captures runtime observation snapshots after resource release.

The completed cleanup result aggregates relevant runtime
errors and resource release errors while preserving their
underlying error identities.

The runtime contribution contains the first and last observed
errors per component. Exactly one observation contributes its
original error once. Repeated error identities are not deduplicated.

Intermediate error identities are not retained.

The factory uses sync.OnceValue to finalize the complete cleanup
operation independently of the resource manager's own lifecycle.

Runtime and resource cleanup errors carry separate phase labels.
Native error wrapping and inspection are preserved.

Recording state does not format error messages. Cleanup error
wrapping and later error inspection may invoke external error
methods. The aggregation contract is not a sandbox for those
implementations or a bound on their execution time or memory use.

The complete cleanup operation, including snapshot capture,
is executed once. Concurrent cleanup callers wait for its
completion and receive the stored result.

Subsequent observations do not change the completed cleanup
result.

Diagnostics remain available after cleanup.

Borrowed console writers are not closed by logger cleanup.
Console delivery can continue while its writer remains valid.

File writes after managed sink closure remain rejected with
fs.ErrClosed. Such later failures may update diagnostic state
but cannot retroactively modify a completed cleanup result.

### Observation and Cleanup Boundary

Cleanup captures a consistent snapshot of each observed state
at its defined snapshot point.

It does not establish a globally atomic snapshot across all
components or wait for every concurrent logger invocation.

A handler that completes or records its failure after snapshot
capture may update live diagnostics without contributing to
the already captured cleanup result.

Applications requiring a final report of all attempted logging
operations must stop and join their logging producers before
calling cleanup.

The observation component does not introduce global write
barriers or additional shutdown coordination.

### Failure Visibility and Limits

Direct Handler.Handle callers continue to receive the original
handler error.

Normal slog.Logger calls do not return handler errors.
Applications can inspect diagnostic snapshots during operation
and check the final cleanup error.

Buffered delivery may defer a physical write failure until a
later write or cleanup operation.

A successful handler invocation does not guarantee durable
storage or successful asynchronous backend maintenance.

Observation captures returned errors. It does not recover
handler panics or guarantee completion of blocked handlers.

No automatic error printing, retry loop, background worker,
network listener, or external dependency is introduced.

The observation component, public diagnostic API, and factory
integration have passed local regression and concurrent lifecycle
acceptance.

Canonical quality gates and native hosted acceptance remain
separate validation requirements.

## Open Design Decisions

The following details require explicit decisions during implementation.

| Area | Decision | Target milestone |
| ---- | -------- | ---------------- |
| Stack traces | Optional path sanitization and configurable capture policy | GLX-08 |
| File acquisition | Eager filesystem validation with the replacement backend | GLX-06 |
| File configuration | Public configuration, defaults, and compatibility | GLX-06 |
| File maintenance | Scheduling, error reporting, retention, and compression | GLX-06 |
| File durability | Explicit synchronization and shutdown policy | GLX-06 |
| Backend migration | Archive compatibility and native integrated acceptance | GLX-06 |
| Telemetry | Optional trace and span correlation | GLX-07 |

Do not treat these open decisions as established API guarantees.

## Documentation Responsibilities

| Document | Responsibility |
| -------- | -------------- |
| [Usage](getting-started.md) | User-facing usage and examples |
| [AGENTS.md](https://github.com/DaniDeer/go-logx/blob/main/AGENTS.md) | Engineering and repository governance |
| [Quality](quality.md) | Findings and acceptance criteria |
| `docs/architecture.md` | Architectural principles and target contracts |
| GoDoc | Public API behavior and usage contracts |

Architecture changes must be accompanied by relevant tests and
documentation updates.
