# go-logx

**Structured logging and bounded structured error diagnostics for Go, built on the standard `log/slog` API.**

Use the existing `*slog.Logger` ecosystem while adding logger construction, context propagation, structured error values, and an isolated file backend.

## Start here

- [Install and create a logger](getting-started.md)
- [Use structured logging](structured-logging.md)
- [Understand attributes](attributes.md) and [structured errors](structured-errors.md)
- [Configure sinks and cleanup](sinks-lifecycle.md)
- Read the [architecture](architecture.md) and [quality record](quality.md)

The repository [README](https://github.com/DaniDeer/go-logx#readme) is the quick entry point. GoDoc is the authoritative reference for exported APIs.

## Current file backend

The GLX-06 implementation integrates go-filesink v0.3.0 for eager
file acquisition, record-oriented delivery, buffering, rotation,
retention, compression and maintenance. Normal logging uses automatic
file management; explicit controls are optional.

These guides describe the development implementation, not a new
published go-logx release. Integrated performance and native platform
acceptance remain subject to the [quality record](quality.md).

The site uses a version-pinned Mermaid runtime packaged with the Zensical UI.
Its upstream license and third-party notices are published under
`third-party/`.
