# Agent Instructions

## Project

go-logx is a reusable, cross-platform structured logging library built
on the Go standard library's `log/slog` package.

- `logx`: logger construction, handlers, sinks, and context propagation.
- `errx`: structured errors and error attribute extraction.
- `attr`: structured attribute construction and composition.
- `internal/dedup`: internal attribute deduplication.
- `internal/console`: handler construction for borrowed output streams.
- `internal/filesink`: backend isolation and managed file lifecycle.
- `internal/lifecycle`: resource ownership and cleanup coordination.
- `internal/observation`: bounded runtime failure diagnostics.
- `examples`: executable examples of public library usage.
- `integration`: isolated external library compatibility tests.
- `benchmark`: reusable performance measurement and analysis tooling.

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
- Isolate third-party file backend types behind internal adapters.
- Keep resource ownership, delivery, and failure observation separate.
- Preserve borrowed resources and terminal owned-resource states.
- Preserve bounded diagnostic history and persistent cleanup results.
- Keep diagnostic reporting and telemetry scheduling application-owned.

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
  Keep Go benchmarks alongside their packages and follow
  [benchmark/README.md](benchmark/README.md).
- Validate external library compatibility in isolated test modules
  without adding their dependencies to the main module.
- Do not weaken tests to make failing implementations pass.
- Use [docs/quality.md](docs/quality.md) as the reference for known findings,
  coverage targets, and release acceptance criteria.
- Update the quality baseline when findings are resolved or new
  material risks are identified.

## Documentation

- Keep user documentation in the Zensical site under `docs/`, with
  `docs/architecture.md` and `docs/quality.md` as authoritative contracts.
  The root README remains the concise repository entry point; GoDoc remains
  authoritative for exported APIs.
- Use GoDoc as the authoritative public API reference.
- Document public contracts, defaults, errors, and lifecycle behavior.
- Keep examples executable and aligned with the public API.
- Avoid duplicating API documentation across multiple files.
- Keep diagrams as Mermaid source in Markdown and use the pinned local runtime;
  do not introduce a runtime CDN dependency.
- Validate documentation with `scripts/verify-documentation.sh`, including
  strict site generation, local Mermaid runtime byte and notice verification,
  and generated-site links.

## Declarative-first engineering

- DEC-01 — Prefer declarative Nix packages, derivations, configuration, and
  native platform mechanisms over custom imperative infrastructure.
- DEC-02 — Evaluate existing tool capabilities before implementing custom
  orchestration.
- DEC-03 — Prefer immutable build inputs, pinned dependencies, reproducible
  environments, and deterministic outputs.
- DEC-04 — Prefer isolated build environments and explicit resource ownership
  over custom locking and synchronization.
- DEC-05 — Keep shell scripts thin, focused, and maintainable. Use them
  primarily for orchestration, verification, and integration where declarative
  mechanisms are insufficient.
- DEC-06 — Before introducing substantial imperative infrastructure, document
  why simpler declarative or native alternatives are insufficient. Obtain
  owner approval for material architectural complexity.
- DEC-07 — Prefer reusable infrastructure patterns across repositories without
  premature abstraction or unnecessary shared frameworks.

These principles apply to engineering infrastructure, packaging,
configuration, deployment, and automation. They do not prohibit necessary
imperative production logic, deterministic regression tests, or focused
verification scripts.

## Validation

The repository's `scripts/verify-*.sh` scripts are the canonical
validation entry points for developers, agents, and CI.

Run the complete quality gate within the canonical development environment:

```bash
nix develop --no-update-lock-file --command ./scripts/verify-all.sh
```

Within an active development environment, run:

```bash
./scripts/verify-all.sh
```

Use focused quality gates during implementation:

| Script | Responsibility |
| -------- | ---------------- |
| `scripts/verify-formatting.sh` | Go formatting and imports |
| `scripts/verify-code.sh` | Module integrity, build, vet, and lint |
| `scripts/verify-tests.sh` | Regression, race detection, and coverage |
| `scripts/verify-security.sh` | Go vulnerability analysis |
| `scripts/verify-documentation.sh` | Markdown, local links, strict site build, Mermaid runtime bytes and notices, and generated-site links |
| `scripts/verify-infrastructure.sh` | Nix, shell, Python tooling, and CI workflows |
| `scripts/verify-all.sh` | Complete quality gate orchestration |
| `scripts/verify-native.sh` | Native platform build, vet, and race tests |

- Register standalone example and integration modules in
  `scripts/verify-external-modules.sh`.
- Run relevant focused checks during implementation.
- Run the complete quality gate before integrated acceptance.
- Keep validation logic in the verification scripts rather than duplicating
  commands in documentation or CI workflows.
- Keep verification scripts non-mutating with respect to source files,
  dependency metadata, and flake inputs.
- Store generated validation artifacts under `dist/`.
- Use `path:$PWD` as the flake reference when evaluating untracked files.
- Do not treat cross-platform static analysis as native runtime validation.
- Report skipped checks and validation failures explicitly.
- Keep GitHub Actions focused on orchestration of verification scripts.
- Pin external GitHub Actions to full commit SHAs.
- Use least-privilege workflow permissions and explicit job timeouts.
- Keep native CI toolchain versions aligned with the canonical Nix toolchain.
- Do not silently disable race detection on supported CI platforms.
- CodeRabbit reviews are advisory. Resolve actionable correctness findings
  against the repository contracts; do not enable automatic approval or code
  changes. Canonical verification remains the merge evidence.
- The Linux AMD64 Nix cache is a build input only: only trusted `main` runs
  populate it, pull requests may restore it read-only, and all gates run on
  every hit and miss. Treat `path:` source snapshots as potentially containing
  ignored or generated workspace files; do not place secrets in the checkout.
  See [`.github/CI-CACHE.md`](.github/CI-CACHE.md) for keys, trust, and
  qualification boundaries.
- On eligible `main` runs, CI prepares and uploads the Pages artifact after
  the canonical quality gate succeeds. Artifact availability alone does not
  qualify publication: deployment waits for the canonical, all native, and
  minimum-Go checks, serializes deployment, and verifies that the checked-out
  `main` revision still matches the validated commit. A manual dispatch on
  `main` can publish the site and requires separate publication authorization.

## Repository Workflow

- Inspect the working tree before making changes.
- Preserve unrelated changes and keep modifications scoped.
- Update tests and documentation when behavior changes.
- Report validation failures and unverified assumptions explicitly.
- Work on appropriately scoped feature, fix, or documentation branches.
- Create coherent local commits after validating each milestone; use
  Conventional Commits with descriptive English messages.
- Push development branches only when authorized, then use a pull request to
  integrate changes into `main`.
- Require successful hosted checks and reconcile actionable CodeRabbit
  findings. Owner acceptance is required before merging.
- Do not commit or push development changes directly to `main`, or bypass
  repository protection rules.
- Releases and documentation publication require separate owner approval.

## Architecture Governance

Follow the architectural principles and target contracts defined in
[docs/architecture.md](docs/architecture.md).

Assess compatibility and update the architecture documentation when
changing established design decisions.
