# Changelog

Notable changes to go-logx are documented here.

The library uses semantic versioning.

## v0.1.0

Initial versioned release of go-logx.

### Features

- Structured logging through the standard Go `log/slog` API.
- Configurable console and rotating JSON file output.
- Context-based logger propagation.
- Structured error wrapping and attribute extraction.
- Bounded error tree traversal and branch-local error context.
- Structured stack inspection and external error integration.
- Static attribute enrichment and optional build metadata.
- Public logger result with cleanup, diagnostics, and optional
  explicit file controls.
- Independent console and file configuration.
- File sink integration using go-filesink v0.3.0.
- Backend-owned buffering, delivery, rotation, retention,
  compression, and scheduled maintenance.
- Bounded diagnostic histories for independent failure domains.
- Concurrency-safe, idempotent resource cleanup.

### Compatibility

- Minimum supported Go version: 1.26.2.
- Qualified on Linux AMD64, Linux ARM64, Windows AMD64,
  and Darwin ARM64.
- Standard `log/slog` and Go error inspection remain the
  primary consumer interfaces.

This release establishes the first versioned public API
of go-logx.

See [getting started](docs/getting-started.md) and
[sinks and lifecycle](docs/sinks-lifecycle.md) for
configuration and operational guidance.

### Qualification

- GLX-06 architecture and lifecycle contracts accepted.
- Functional, concurrency, performance, and resource
  qualification completed.
- Performance regression disposition and real-backend
  failure qualification limitations accepted.
- Automated review findings corrected and validated.
- Canonical and native merged-main qualification passed.
- GitHub Pages documentation deployment completed.

The GLX-06 integration was accepted on 2026-12-16.

The configured vulnerability checks reported no
vulnerabilities at the time of qualification.

See the [quality record](docs/quality.md) and
[performance documentation](docs/performance.md) for
qualification evidence and accepted limitations.

### Known limitations

- Direct record delivery includes the cost of backend
  integrity and safety verification.
- Buffering and successful cleanup do not guarantee
  power-loss durability.
- Delivery scheduling objectives are not real-time deadlines.
- Resource characterization does not establish universal
  heap or RSS ceilings.
- Actual native storage failures were not comprehensively
  reproduced at the public consumer boundary.
- Applications remain responsible for controlled directory
  mutation and exclusive file writer ownership.
