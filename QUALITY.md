# Quality and Security Baseline

## Purpose

This document records the engineering quality baseline, known architectural
findings, security assessment, and release acceptance criteria for go-logx.

The objective is a reliable, lightweight, cross-platform structured logging
and error library that integrates naturally with the Go standard library.

Structured errors are a core capability of go-logx, alongside structured
logging. Both capabilities must remain independently usable.

## Engineering Baseline

- Nix-managed development environment.
- Go 1.26.12 development toolchain.
- Minimum Go version declared in `go.mod`: 1.26.2.
- Explicit static analysis and linting configuration.
- Race-enabled regression tests.
- Automated statement coverage collection.
- Source-based vulnerability analysis.
- Reusable verification scripts shared by developers, agents, and CI.

The canonical validation entry point is:

```bash
nix develop --no-update-lock-file --command ./scripts/verify-all.sh
```

See [AGENTS.md](AGENTS.md) for engineering governance and
[README.md](README.md) for library usage.

## Coverage Baseline

The initial assessment uses consolidated statement coverage across the
production library packages, including coverage contributed by example tests.

| Package | Covered statements | Total statements | Coverage |
| ------- | ------------------ | ---------------- | -------- |
| `attr` | 18 | 19 | 94.7% |
| `errx` | 98 | 104 | 94.2% |
| `internal/dedup` | 8 | 8 | 100% |
| `logx` | 5 | 54 | 9.3% |
| Total | 129 | 185 | 69.7% |

Coverage profiles may contain duplicate instrumentation blocks.
Package-level calculations must consolidate identical blocks before
calculating statement coverage.

Statement coverage does not demonstrate semantic correctness, concurrency
safety, resource ownership, or complete error-path validation.

The principal coverage gap is the logger factory and handler infrastructure.

## Security Baseline

The assessment using Go 1.26.12 reported:

| Assessment | Result |
| ---------- | ------ |
| Linux symbol-level vulnerabilities | 0 |
| Windows symbol-level vulnerabilities | 0 |
| Package-level vulnerabilities | 0 |
| Module-level vulnerabilities | 1 |

### Vulnerability Register

| Vulnerability | Component | Status |
| ------------- | --------- | ------ |
| [GO-2026-7052](https://pkg.go.dev/vuln/GO-2026-7052) | Go standard library | Remediated by Go 1.26.12 |
| [GO-2026-7038](https://pkg.go.dev/vuln/GO-2026-7038) | Go standard library | No reachable vulnerable symbols identified; monitor |

GO-2026-7038 concerns excessive memory consumption during JSON decoding.
The reported fix is Go 1.27.5.

The current assessment does not identify a reachable vulnerable execution
path in go-logx. This finding is not currently a release blocker, subject
to reassessment when the code, toolchain, dependencies, or vulnerability
database changes.

No vulnerability suppression or scanner exclusion has been introduced.

Vulnerability scan results are time-dependent and do not establish the
absence of security defects.

## Architectural Findings

The following findings originate from static source review.
Their effects must be confirmed through focused tests where applicable.

Priority definitions:

- P0: Critical functional or operational contract.
- P1: High-priority correctness, security, or lifecycle requirement.
- P2: Important semantic, maintainability, or efficiency concern.
- P3: Minor improvement or documentation clarification.

### Logger Factory

| ID | Finding | Priority |
| -- | ------- | -------- |
| LF-01 | File initialization errors may be deferred until writing or flushing | P1 |
| LF-02 | Flush failure prevents the file close operation | P1 |
| LF-03 | Cleanup is not synchronized with active buffered writes | P1 |
| LF-04 | Repeated cleanup behavior is not explicitly defined | P1 |
| LF-05 | Cleanup stops after the first closer error | P2 |
| LF-06 | Rotation, retention, and buffering settings are fixed | P2 |
| LF-07 | Behavior without configured sinks is not documented | P2 |
| LF-08 | Runtime sink error reporting is not explicitly defined | P1 |
| LF-09 | Buffered records may remain unwritten until cleanup | P2 |
| LF-10 | Resource ownership and post-cleanup behavior are unspecified | P1 |

### MultiHandler

| ID | Finding | Priority |
| -- | ------- | -------- |
| MH-01 | Dispatch does not respect individual handler level filters | P0 |
| MH-02 | A handler failure prevents subsequent handler execution | P0 |
| MH-03 | Records are forwarded without defensive cloning | P1 |
| MH-04 | The constructor retains the caller's handler slice | P1 |
| MH-05 | Nil handler behavior is undefined | P1 |
| MH-06 | Concurrency contracts are not explicitly validated | P1 |
| MH-07 | Empty attribute and group semantics require validation | P2 |
| MH-08 | All production MultiHandler methods lack test coverage | P0 |

### Logger Tests

| ID | Finding | Priority |
| -- | ------- | -------- |
| LT-01 | Test helpers duplicate production enrichment logic | P0 |
| LT-02 | Existing enrichment tests bypass the public logger factory | P0 |
| LT-03 | Existing enrichment tests bypass MultiHandler | P0 |
| LT-04 | Every-line enrichment tests validate only one record | P1 |
| LT-05 | Build runtime version is checked only by prefix | P2 |
| LT-06 | Combined enrichment test does not validate its named order contract | P2 |
| LT-07 | Test helper documentation incorrectly describes factory usage | P3 |

### Attributes and Deduplication

| ID | Finding | Priority |
| -- | ------- | -------- |
| AT-01 | BADKEY documentation describes a prefix instead of a key | P3 |
| AT-02 | Mixed arguments require explicit slog compatibility validation | P2 |
| AT-03 | Group helper lacks test coverage | P3 |
| AT-04 | Merge allocation overhead requires benchmark-based assessment | P3 |
| DD-01 | Group collision semantics require explicit documentation | P2 |
| DD-02 | Empty-key group deduplication semantics require review | P2 |

### Context Propagation

| ID | Finding | Priority |
| -- | ------- | -------- |
| CT-01 | A stored nil logger bypasses the default logger fallback | P1 |
| CT-02 | Implicit global default logger fallback requires documentation | P2 |
| CT-03 | Context lifecycle preservation requires explicit contract tests | P2 |

### Structured Errors

| ID | Finding | Priority |
| -- | ------- | -------- |
| ER-01 | Stack detection does not consistently traverse error trees | P1 |
| ER-02 | Repeated error inspection may increase traversal costs | P2 |
| ER-03 | Reflection invokes external stack provider methods | P1 |
| ER-04 | Stack detection accepts overly broad return value types | P2 |
| ER-05 | Attribute accessors expose internal slices | P1 |
| ER-06 | Stack accessors expose internal slices | P1 |
| ER-07 | Automatic stack capture requires performance assessment | P2 |
| ER-08 | Stack frames may expose sensitive build or filesystem paths | P1 |
| ER-09 | Stack capture depth is fixed | P3 |
| ER-10 | External stack detection and rendering are inconsistent | P1 |
| ER-11 | Attribute extraction traverses linear chains only | P1 |
| ER-12 | MultiError exposes its internal child error slice | P1 |
| ER-13 | Wrapping and enrichment can lose structured cause information | P1 |
| ER-14 | Innermost stack selection traverses linear chains only | P1 |
| ER-15 | User attributes can collide with reserved rendering fields | P1 |
| ER-16 | Nested causes may repeat attributes and error messages | P2 |
| ER-17 | Structured rendering repeatedly traverses error chains | P2 |
| ER-18 | Error rendering has no explicit traversal or depth bound | P2 |
| ER-19 | MultiError flat-list documentation is imprecise | P3 |
| ER-20 | External stack provider rendering requires a unified contract | P1 |

ER-10 and ER-20 describe related aspects of the same architectural concern
and should be addressed together.

## Architecture Constraints

The following constraints guide remediation:

- Preserve compatibility with `log/slog` and standard Go error semantics.
- Keep structured errors a first-class library capability.
- Support error enrichment without requiring logging at every layer.
- Preserve structured information across wrapping and composition.
- Preserve independent error branches rather than silently merging
  unrelated attributes.
- Define resource ownership and lifecycle responsibilities explicitly.
- Prefer immutable derived handlers and error containers.
- Avoid global mutable configuration.
- Avoid speculative abstractions and mandatory external frameworks.
- Do not introduce implicit network listeners or telemetry exporters.
- Evaluate performance using reproducible benchmarks.
- Preserve public APIs unless a breaking change is explicitly approved.

Changes to the structured error output schema, reserved attribute behavior,
and stack capture policy require explicit compatibility assessment.

## Release Acceptance Criteria

### Coverage Targets

The following statement coverage targets apply to future release readiness.
They are not yet enforced as CI thresholds.

| Package | Minimum target |
| ------- | -------------- |
| `attr` | 95% |
| `errx` | 95% |
| `internal/dedup` | 100% |
| `logx` | 90% |
| Total library | 90% |

Coverage targets supplement functional acceptance criteria.
Tests must exercise production implementations rather than duplicate
production logic.

### Functional Contracts

Release acceptance requires validation of:

- Public logger factory and actual sink output.
- Independent sink level filtering.
- Handler dispatch, error isolation, and record ownership.
- Standard `slog.Handler` semantics using `testing/slogtest`.
- Concurrent logging and resource cleanup.
- File initialization, flushing, closing, rotation, and retention.
- Explicit cleanup idempotency and post-cleanup behavior.
- Context logger fallback and lifecycle preservation.
- Standard Go error inspection and error tree composition.
- Structured error rendering and attribute precedence.
- Defensive slice ownership and reserved field handling.
- Stack capture, rendering, and sensitive information boundaries.

### Security and Platform Acceptance

- No known reachable vulnerabilities without explicitly approved
  risk assessment.
- No undocumented vulnerability suppressions.
- No unintended credential or sensitive payload logging.
- No unbounded background activity or resource consumption.
- Successful native Linux, Windows, and macOS validation.
- Successful race-enabled regression tests.
- Successful complete repository quality gate.

## Remediation Roadmap

| Milestone | Scope |
| --------- | ----- |
| GLX-05 | Architecture, API contracts, handlers, and structured errors |
| GLX-06 | go-filesink integration, file sink configuration, and lifecycle acceptance |
| GLX-07 | Optional OpenTelemetry correlation |
| GLX-08 | Performance, resource efficiency, and security hardening |
| GLX-09 | Release readiness |
| GLX-10 | hyperv-connect integration |

Finding IDs should be referenced in regression tests or commit descriptions
where useful. A finding is resolved only after its intended contract has
been implemented and validated.

## Outstanding Validation

- Native Windows and macOS execution.
- GitHub Actions execution and platform matrix.
- Separate example module validation.
- Explicit logger initialization and cleanup failure tests.
- Concurrent sink lifecycle tests.
- Forced HTTP example shutdown with active handlers.
- Reproducible performance benchmarks.

The baseline must be reassessed before release and after material
architecture, dependency, or toolchain changes.

## Implementation Progress

### GLX-05.2 MultiHandler Correctness and Concurrency

Local implementation and integrated acceptance completed on 2026-12-11.

| Finding | Status | Resolution |
| ------- | ------ | ---------- |
| MH-01 | Resolved | Individual child handler level checks and dynamic level validation. |
| MH-02 | Resolved | Ordered fan-out and standard error aggregation using errors.Join. |
| MH-03 | Resolved | Independent records using slog.Record.Clone. |
| MH-04 | Resolved | Defensive constructor slice ownership. |
| MH-05 | Resolved | Explicit nil interface and empty handler semantics. |
| MH-06 | Resolved | Immutable composition, independent attribute slices, and concurrent derivation tests. |
| MH-07 | Resolved | Empty derivation semantics and standard handler conformance tests. |
| MH-08 | Resolved | Complete MultiHandler statement coverage and behavioral regression tests. |

Validation evidence:

- All 14 MultiHandler test functions passed.
- All 34 standard slogtest cases passed across two child handlers.
- Concurrent logging stress test passed 100 repetitions.
- All 409,600 emitted records were validated during the stress test.
- Extended behavioral tests passed 100 repetitions.
- No data races were detected during the executed tests.
- All five MultiHandler production functions achieved 100% statement coverage.
- All six integrated quality gates passed.
- No reachable vulnerabilities were reported.
- Repository content remained unchanged during verification.

#### Updated Coverage

| Package | Covered statements | Total statements | Coverage |
| ------- | -----------------: | ---------------: | -------: |
| attr | 18 | 19 | 94.7% |
| errx | 98 | 104 | 94.2% |
| internal/dedup | 8 | 8 | 100.0% |
| logx | 33 | 65 | 50.8% |
| Total | 157 | 196 | 80.1% |

The original coverage baseline remains unchanged for historical comparison.

Overall statement coverage increased from 69.7% to 80.1%.
The principal remaining logx coverage gaps concern the logger factory,
context integration, and resource lifecycle.

Native CI validation of the corrected implementation remains pending.
The previously accepted CI baseline does not establish native runtime
acceptance of subsequent implementation changes.

### GLX-05.3 Logger Factory and Dependency Decision

The logger factory test baseline was reassessed on 2026-12-11.
Factory initialization and resource lifecycle acceptance remain incomplete.

| Finding | Status | Resolution |
| ------- | ------ | ---------- |
| LF-01 | Open | Initialization failure tests reproduced and deferred to GLX-06. |
| LF-02 to LF-06 | Open | File sink integration and lifecycle acceptance required. |
| LF-07 | Resolved | Zero-value configuration provides a valid no-op logger. |
| LF-08 to LF-10 | Open | Runtime error reporting, buffering, and resource ownership require acceptance. |
| LT-01 | Resolved | Tests exercise production enrichment logic. |
| LT-02 | Resolved | Enrichment tests use the public logger factory. |
| LT-03 | Resolved | Enrichment tests exercise production handler composition. |
| LT-04 | Resolved | Enrichment is validated across multiple records. |
| LT-05 | Resolved | Build runtime version is checked against runtime.Version. |
| LT-06 | Resolved | Combined enrichment test validates the intended combined behavior. |
| LT-07 | Resolved | Misleading test helper documentation was removed. |

#### Factory Validation

- Seven factory and enrichment tests passed with race detection enabled.
- Existing file contents were preserved during initialization and subsequent
  logging.
- Zero-value configuration produced a valid no-op logger.
- Two initialization failure tests reproduced LF-01.
- Both failing acceptance tests are temporarily skipped with an explicit
  reference to LF-01 and GLX-06.
- The deferred tests retain their original assertions.

The skipped tests do not represent accepted behavior or resolved findings.
They must be enabled and pass before release acceptance.

#### File Sink Dependency Decision

A comparative evaluation of file sink implementations was completed.
The evaluation included dependency analysis, source review, lifecycle
assessment, and focused runtime validation.

None of the evaluated alternatives satisfied all required architecture
contracts without additional remediation.

The approved decision is to develop an independent file sink library:

[go-filesink](https://github.com/DaniDeer/go-filesink)

The library is developed independently and targets:

- Explicit resource initialization and ownership.
- Deterministic and concurrency-safe resource lifecycle.
- Data integrity and safe filesystem operations.
- Controlled rotation, retention, and compression.
- Observable operational errors.
- Bounded resource consumption.
- Native cross-platform compatibility.
- Go standard library only for production dependencies.

The existing lumberjack dependency remains transitional until GLX-06.

Detailed third-party findings are maintained separately for responsible
disclosure and are not part of this public document.

#### Development Sequencing

Development of go-filesink proceeds independently of go-logx.

The following work can continue without the new file sink implementation:

| Milestone | Scope |
| --------- | ----- |
| GLX-05.4 | Attribute handling and deduplication |
| GLX-05.5 | Context propagation |
| GLX-05.6 | Structured error contracts |
| GLX-05.7 | Error chains, trees, and stack traces |
| GLX-05.8 | Structured error rendering |
| GLX-05.9 | Integrated acceptance of independent architecture contracts |
| GLX-06 | go-filesink integration and file sink acceptance |

Final integrated acceptance remains dependent on GLX-06.

#### Release Blockers

- Replacement of the transitional lumberjack dependency.
- Resolution of LF-01 and all remaining file sink lifecycle findings.
- Removal of the temporary LF-01 test skips.
- Successful integrated and native cross-platform acceptance.

Passing the current regression suite does not establish release readiness.

#### GLX-05.3 Integrated Validation

Local integrated verification completed on 2026-12-11.

- All six repository quality gates passed in 42 seconds.
- Go 1.26.12 and Nix 2.36.0 were used.
- Static analysis reported zero issues.
- Race-enabled regression tests passed.
- Seven focused logger factory and enrichment tests passed.
- Two LF-01 acceptance tests remain explicitly deferred.
- Linux and Windows-target vulnerability analysis reported zero reachable
  vulnerabilities and zero findings in imported packages.
- One module-level vulnerability finding remains for each target.
- Documentation linting and offline link validation passed.

Native cross-platform acceptance of the current implementation remains
pending.

#### GLX-05.3 Coverage

| Package | Covered statements | Total statements | Coverage |
| ------- | -----------------: | ---------------: | -------: |
| attr | 18 | 19 | 94.7% |
| errx | 98 | 104 | 94.2% |
| internal/dedup | 8 | 8 | 100.0% |
| logx | 58 | 65 | 89.2% |
| Total | 182 | 196 | 92.9% |

Coverage was aggregated from unique source blocks and cross-checked
against the Go coverage summary.

Overall statement coverage increased from 80.1% to 92.9%.
The logx package coverage increased from 50.8% to 89.2%.

The overall coverage target has been reached. Individual package
targets and outstanding functional acceptance criteria remain applicable.

No production implementation was changed during this checkpoint.

### GLX-05.4 Attribute Handling and Deduplication

Local implementation and integrated acceptance completed on 2026-12-11.

| Finding | Status | Resolution |
| ------- | ------ | ---------- |
| AT-01 | Resolved | Corrected malformed argument documentation. |
| AT-02 | Resolved | Native slog record compatibility tests. |
| AT-03 | Resolved | Native group construction compatibility tests. |
| AT-04 | Resolved | Direct merge with shared deduplication state. |
| DD-01 | Resolved | Explicit first-wins and atomic named group contracts. |
| DD-02 | Resolved | Transparent processing of unnamed groups. |

#### Behavioral Validation

- Twelve native slog argument compatibility cases passed.
- Seven native group compatibility cases passed.
- Twelve merge contract cases passed.
- Seven previously failing merge contracts were corrected.
- Independent result slice ownership was validated.
- Direct internal deduplication tests passed.
- Three race-enabled regression runs passed for attr, errx, and dedup.
- All six integrated quality gates passed in 40 seconds.
- No new dependencies or public API signature changes were introduced.

#### Merge Performance

Benchmarks were executed on Linux AMD64 using Go 1.26.12,
one logical processor, five repetitions, and a 500 ms benchmark duration.

The following table reports median execution times and measured
allocation statistics.

| Scenario | ns/op before | ns/op after | B/op before | B/op after | Allocs before | Allocs after |
| -------- | -----------: | ----------: | ----------: | ---------: | ------------: | -----------: |
| Empty | 17.51 | 15.22 | 0 | 0 | 0 | 0 |
| SingleGroup | 312.8 | 187.7 | 256 | 128 | 2 | 1 |
| DisjointGroups | 461.2 | 245.5 | 400 | 160 | 3 | 1 |
| OverlappingGroups | 554.4 | 290.2 | 608 | 240 | 3 | 1 |
| InlineGroups | 597.9 | 420.3 | 608 | 368 | 4 | 2 |
| MultipleErrorLayers | 2398 | 1401 | 3352 | 1480 | 8 | 4 |

Direct merging eliminates intermediate attribute slice construction.

For the multiple error layers scenario:

- Median execution time decreased by approximately 41.6%.
- Allocated bytes decreased by approximately 55.8%.
- Allocations decreased by 50%.

These measurements describe the executed benchmark environment
and do not establish universal performance guarantees.

#### Updated Coverage

- All attr production functions achieved 100% statement coverage.
- All internal deduplication functions achieved 100% statement coverage.
- Overall library statement coverage increased from 92.9% to 93.7%.

Native cross-platform acceptance remains pending.

The outstanding GLX-06 file sink integration and deferred LF-01
acceptance tests remain release blockers.

### GLX-05.5 Context Handling

Local implementation and focused acceptance completed on 2026-12-11.

| Finding | Status | Resolution |
| ------- | ------ | ---------- |
| CT-01 | Resolved | Nil logger detection and standard default fallback. |
| CT-02 | Resolved | Dynamic default logger semantics documented and tested. |
| CT-03 | Resolved | Context lifecycle preservation and ownership contracts. |

#### Behavioral Validation

- Both previously failing nil logger acceptance tests passed.
- Parent logger shadowing and preservation were validated.
- Context cancellation, deadlines, and unrelated values were preserved.
- Stored loggers remained independent of global default logger changes.
- The current standard default logger was returned for missing or
  nil stored loggers.
- Context operations did not modify the global default logger.
- Seven new context tests passed 100 race-enabled repetitions,
  totaling 700 successful test executions.
- No new dependencies or public API signature changes were introduced.

Context propagation does not own logger resources.
Resource lifecycle acceptance remains part of GLX-06.

Native cross-platform acceptance remains pending.

### GLX-05.6 Structured Error Contracts

Local implementation and focused acceptance completed on 2026-12-11.

| Finding | Status | Resolution |
| ------- | ------ | ---------- |
| ER-05 | Resolved | Defensive attribute slice ownership. |
| ER-06 | Resolved | Defensive stack frame and stack trace ownership. |
| ER-12 | Resolved | Defensive multi-error child slice ownership. |
| ER-19 | Resolved | Ordered nested error composition documented and tested. |

#### Behavioral Validation

- Four previously failing ownership acceptance tests passed.
- Four native Go error compatibility tests passed.
- Five enrichment and composition contract tests passed.
- Native errors.Is, errors.As, and errors.Unwrap behavior was preserved.
- Mixed native and structured error chains were validated.
- Nested multi-error branches retained their identity and order.
- Independent enrichment preserved the original error attributes.
- Outermost attribute and inline group precedence were validated.
- Caller-owned input slices remained independent of joined errors.
- Concurrent enrichment passed 100 race-enabled repetitions.
- The concurrent stress test validated 102,400 enrichments.
- No data races were detected during the executed stress tests.
- No new dependencies or public API signature changes were introduced.

Defensive copying uses the Go standard library slices.Clone function.

Concurrent access guarantees depend on the safety of underlying
external errors and arbitrary values stored inside attributes.

Error tree traversal, external stack providers, stack capture policy,
and structured rendering remain subject to GLX-05.7 and GLX-05.8.

Native cross-platform acceptance remains pending.
