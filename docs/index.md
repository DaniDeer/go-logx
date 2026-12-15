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

The current release uses the repository's transitional Lumberjack-backed file sink. The architecture and qualification records describe its current limitations and the separately planned backend integration. Do not infer future backend behavior from this site or from go-filesink documentation.

The site uses a version-pinned Mermaid runtime packaged with the Zensical UI.
Its upstream license and third-party notices are published under
`third-party/`.
