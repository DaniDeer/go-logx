# Architecture

## Purpose

go-logx provides lightweight, composable building blocks for
structured logging, structured errors, and attribute processing.

The library extends native Go capabilities rather than replacing
standard logging or error handling with a proprietary framework.

This document defines architectural principles and target behavioral
contracts. Target contracts are not necessarily implemented yet.

See [QUALITY.md](QUALITY.md) for known implementation gaps and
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

The library consists of three public packages and one internal
implementation package.

| Package | Responsibility |
| ------- | -------------- |
| attr | Structured attribute processing |
| errx | Structured error creation, enrichment, and representation |
| logx | Logger construction, handler composition, and lifecycle |
| internal/dedup | Internal attribute deduplication |

The dependency direction is:

- errx depends on attr.
- attr depends on internal/dedup.
- logx is independent of errx and attr.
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

New creates a structured error.

Wrap adds message context and optional structured attributes while
preserving the underlying error.

With adds structured attributes without changing the underlying
error message.

Wrap and With return nil when given a nil error.

Enrichment must not mutate existing error objects.

### Error Compatibility

Structured errors must support native Go error inspection through:

- errors.Is
- errors.As
- Unwrap() error
- Unwrap() []error, where applicable

Join combines independent non-nil errors and returns nil when
no non-nil errors are supplied.

Independent error branches must retain their individual context.

### Attribute Ownership

Linear error chains use outermost attribute precedence.

Attribute extraction must not combine unrelated branches into
a misleading shared context.

Error.Attrs, Error.StackFrames, Error.StackTrace, and
MultiError.Unwrap return defensive copies of their slices.

Join preserves the order and identity of non-nil child errors.
Nested multi-error structures are preserved rather than flattened.

Enrichment creates independent error wrappers without modifying
the underlying error objects.

Concurrent inspection and enrichment of shared errx error objects
are supported when the underlying errors and contained values
are themselves safe for concurrent access.

Arbitrary mutable values stored inside attributes are not
implicitly deep-copied. Defensive slice ownership does not imply
transitive immutability or synchronization of external objects.

### Stack Traces

Stack traces are diagnostic information rather than a requirement
for error propagation.

Avoid redundant stack capture during linear error enrichment.

The stack capture policy must balance diagnostic usefulness,
runtime overhead, compatibility, and privacy.

Independent error branches may contain independent stack traces.

### Structured Representation

Structured errors integrate with logging through slog.LogValuer.

Rendering must preserve meaningful error context and causality
without requiring a specific logger implementation.

Rendering must have bounded traversal and resource consumption.

Changes to existing structured output require a compatibility
assessment.

## Logging Contracts

### Logger Construction

The logger factory returns a native slog.Logger, an explicit cleanup
function, and an initialization error.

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

Post-cleanup logging behavior must be explicitly defined.

## Operational Boundaries

The core library must not implicitly provide network listeners,
telemetry exporters, remote log delivery, or unbounded asynchronous
queues.

Optional integrations must preserve independent package consumption
and require explicit configuration.

Managed file rotation and any future buffering workers must have
defined resource limits and lifecycle behavior.

## Open Design Decisions

The following details require explicit decisions during implementation.

| Area | Decision |
| ---- | -------- |
| Attributes | Unnamed group deduplication |
| Error trees | Branch traversal and attribute extraction |
| Error rendering | Reserved keys and structured cause representation |
| Stack traces | Capture policy, external providers, and path privacy |
| Logger factory | Empty sink configuration and initialization failure handling |
| Cleanup | Error persistence and behavior after closure |
| File sinks | Buffering, rotation, retention, and durability |
| Telemetry | Optional trace and span correlation |

Do not treat these open decisions as established API guarantees.

## Documentation Responsibilities

| Document | Responsibility |
| -------- | -------------- |
| [README.md](README.md) | Usage and examples |
| [AGENTS.md](AGENTS.md) | Engineering and repository governance |
| [QUALITY.md](QUALITY.md) | Findings and acceptance criteria |
| ARCHITECTURE.md | Architectural principles and target contracts |
| GoDoc | Public API behavior and usage contracts |

Architecture changes must be accompanied by relevant tests and
documentation updates.
