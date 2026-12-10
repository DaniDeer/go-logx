# Agent Instructions

## Project

go-logx is a reusable, cross-platform structured logging library built
on the Go standard library's `log/slog` package.

- `logx`: logger construction, handlers, sinks, and context propagation.
- `errx`: structured errors and error attribute extraction.
- `attr`: structured attribute construction and composition.
- `internal/dedup`: internal attribute deduplication.
- `examples`: executable examples of public library usage.

Keep the library independent of consuming applications and deployment
infrastructure.

## Development Environment

- Nix is the canonical source of development tools and versions.
- Use `nix develop` or the provisioned devcontainer toolchain.
- Preserve `GOTOOLCHAIN=local`.
- Preserve the minimum Go version declared in `go.mod`.
- Do not update dependencies, toolchains, or flake inputs implicitly.
- Prefer the Go standard library over external dependencies.
- Justify new dependencies with concrete functional requirements.

## Architecture and API

- Keep public logging APIs compatible with `log/slog`.
- Prefer explicit dependencies over global mutable state.
- Keep application-specific policies outside the library.
- Preserve public API compatibility unless a breaking change is approved.
- Keep internal implementation details unexported where possible.
- Define ownership and lifecycle responsibilities explicitly.
- Preserve standard Go error wrapping and inspection semantics.
- Do not introduce speculative abstractions or premature optimizations.

## Implementation Quality

- Follow idiomatic Go and keep implementations simple.
- Use explicit error handling; do not silently discard failures.
- Ensure concurrency safety where required by public contracts.
- Keep resource ownership, cleanup, and shutdown behavior explicit.
- Avoid unbounded resource consumption and background activity.
- Support Windows and Linux without unnecessary platform assumptions.
- Write code, comments, documentation, and commit messages in English.

## Security and Privacy

- Never include secrets or credentials in logs or test fixtures.
- Do not introduce implicit network listeners or telemetry exporters.
- Avoid collecting sensitive data automatically.
- Treat external input and log attributes as potentially untrusted.
- Evaluate security and operational implications of dependency changes.

## Testing

- Test public contracts and critical internal behavior.
- Use table-driven tests where appropriate.
- Test error paths, concurrency, and resource lifecycle behavior.
- Use temporary directories and deterministic fixtures for file I/O.
- Avoid external services and uncontrolled timing dependencies in tests.
- Validate performance claims with reproducible benchmarks.
- Do not weaken tests to make failing implementations pass.

## Documentation

- Keep documentation README-first and example-driven.
- Use GoDoc as the authoritative public API reference.
- Document public contracts, defaults, errors, and lifecycle behavior.
- Keep examples executable and aligned with the public API.
- Avoid duplicating API documentation across multiple files.
- Introduce additional documentation infrastructure only when justified.
- Validate Markdown with the repository's markdownlint configuration.

## Validation

Run relevant checks within the canonical development environment:

```bash
go mod verify
go build -mod=readonly ./...
go vet -mod=readonly ./...
go test -mod=readonly -race -count=3 -timeout=90s ./...
```

For cross-platform static analysis:

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet -mod=readonly ./...
```

For Nix changes:

```bash
nixfmt --check flake.nix
nix flake check --no-build --all-systems --no-update-lock-file
```

Use `path:$PWD` as the flake reference when evaluating untracked files.

For shell script changes, run ShellCheck.

## Repository Workflow

- Inspect the working tree before making changes.
- Preserve unrelated changes and keep modifications scoped.
- Update tests and documentation when behavior changes.
- Report validation failures and unverified assumptions explicitly.
- Create focused local commits after validated milestones.
- Use Conventional Commits with descriptive English messages.
- Do not push, tag, publish, or release without explicit approval.
