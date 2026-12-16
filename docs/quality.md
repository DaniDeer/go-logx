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

See [repository engineering governance](https://github.com/DaniDeer/go-logx/blob/main/AGENTS.md)
and [usage documentation](getting-started.md) for library guidance.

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

At the initial assessment, the principal coverage gap was the logger
factory and handler infrastructure. Later results are recorded below.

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

- Actual filesystem acquisition failure validation with go-filesink.
- Removal of the two deferred LF-01 acceptance test skips.
- File sink configuration, maintenance, and migration acceptance.
- Integrated lifecycle acceptance with the replacement backend.
- Canonical and native acceptance of the current GLX-06 revision.
- Stack path privacy and optional sanitization policy.
- Reassessment of known module-level vulnerabilities before release.

Separate example and integration module validation is included in
the canonical local quality gates.

Reproducible attribute merge and structured error performance
benchmarks have been executed. Further performance validation
remains subject to future implementation changes and release scope.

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

### GLX-05.7 Error Architecture and Rendering

Local implementation and focused performance acceptance completed
on 2026-12-11.

The implementation preserves native Go error composition and public
function signatures while introducing bounded, branch-aware diagnostic
rendering.

See [architecture.md](architecture.md) for the normative rendering,
ownership, compatibility, resource-bound, and provider contracts.

#### Implementation Milestones

| Revision | Scope |
| -------- | ----- |
| `15c60d3` | Bounded error-tree traversal |
| `6ad44a5` | Branch-local attribute context selection |
| `10f51c6` | External stack normalization and selection |
| `e0eee61` | Standalone example and integration module verification |
| `9168d0d` | Bounded branch-aware error rendering |
| `f1d791e` | Reusable benchmark and profiling infrastructure |
| `859eb7a` | Structured rendering allocation optimizations |

These are locally validated implementation checkpoints.
Hosted cross-platform acceptance is recorded below.

#### Structured Error Finding Resolution

| Finding | Status | Resolution or remaining limitation |
| ------- | ------ | ---------------------------------- |
| ER-01 | Resolved | Bounded branch-aware error-tree inspection. |
| ER-02 | Mitigated | Structural snapshots avoid repeated provider traversal during rendering; context selection still has processing costs. |
| ER-03 | Mitigated | External stack method signatures and return representations are validated; provider execution remains a trust boundary. |
| ER-04 | Resolved | Explicit supported stack representations and unsupported stack handling. |
| ER-05 | Resolved | Defensive attribute slice ownership retained. |
| ER-06 | Resolved | Defensive stack slice ownership retained. |
| ER-07 | Assessed | Construction and rendering performance measured using reproducible benchmarks. |
| ER-08 | Open | Stack paths may expose filesystem or build information; sanitization policy remains open. |
| ER-09 | Deferred | Fixed capture and normalization limits retained; configurability is outside the current scope. |
| ER-10 | Resolved | Unified stack inspection, normalization, selection, and diagnostic representation. |
| ER-11 | Resolved | Explicit shared linear context with independent branch isolation. |
| ER-12 | Resolved | Defensive multi-error child slice ownership retained. |
| ER-13 | Resolved | Construction-origin-aware diagnostic cause selection. |
| ER-14 | Resolved | Stack selection respects independent linear diagnostic contexts. |
| ER-15 | Mitigated | Reserved static keys are filtered; arbitrary dynamically resolved attributes remain a trust boundary. |
| ER-16 | Accepted | Repeated context in nested causes is retained as part of the diagnostic representation. |
| ER-17 | Mitigated | Snapshot-based rendering and measured allocation reductions; no universal linear-complexity guarantee. |
| ER-18 | Resolved | Explicit traversal, message, attribute, and normalized stack bounds. |
| ER-19 | Resolved | Ordered nested multi-error composition and rendering documented. |
| ER-20 | Resolved | Unified provider contract with dedicated pkg/errors integration tests. |

Resolved findings refer to the documented implementation contracts.
They do not imply that arbitrary external error implementations
are sandboxed or that all diagnostic resource consumption is bounded
by a single global byte or time limit.

#### Behavioral Validation

The local regression suite validates:

- Native Go error identity, wrapping, and inspection.
- Defensive slice ownership and independent enrichment.
- Bounded traversal of linear and multi-error structures.
- Comparable and non-comparable cyclic error structures.
- Independent rendering of shared children in separate branches.
- Preservation of captured numeric branch indices.
- Shared linear attribute precedence and branch isolation.
- Native and supported external stack normalization.
- Unsupported stack presence and diagnostic representation.
- Construction-origin-aware diagnostic causes.
- Typed-nil diagnostic handling.
- Static reserved-key filtering.
- Local and global attribute capture limits.
- Attribute group depth and diagnostic message limits.
- Root-level incomplete rendering diagnostics.
- Concurrent rendering of shared immutable error structures.
- Rendering through the standard slog JSON handler.

The renderer does not automatically delegate error-tree node
representation to external LogValuer or JSON marshaler implementations.

Arbitrary values within user attributes remain subject to the
selected logging handler's own resolution and serialization behavior.

#### External Library Integration

Integration with pkg/errors v0.9.1 was validated using actual library
errors in an isolated Go test module.

The integration tests cover normalized origin frames, linear
enrichment, native wrapping, error inspection, and structured JSON
stack output.

Standalone modules are validated through
[external-module verification script](https://github.com/DaniDeer/go-logx/blob/main/scripts/verify-external-modules.sh).

The external dependency remains outside the main library module.

Compatibility with cockroachdb/errors has not been validated.

#### Reproducible Benchmark Infrastructure

Performance tooling is documented in
[benchmark documentation](https://github.com/DaniDeer/go-logx/blob/main/benchmark/README.md).

The infrastructure provides:

- Identical benchmark fixtures across compared revisions.
- Isolated Git worktrees and alternating measurement rounds.
- Median execution time and allocation analysis.
- CPU and allocation profiling.
- Diagnostic JSON output comparisons.
- Generated measurement artifacts outside version control.
- Seven deterministic Python analysis tests integrated into the
  infrastructure quality gate.

Python 3 is supplied by the canonical Nix development toolchain.
No additional Go modules or Python packages are required.

Routine CI validates the benchmark source and tooling rather than
executing the full performance measurement matrix.

#### Rendering Baseline Assessment

The original renderer at revision e0eee61 was compared with the
bounded branch-aware renderer at revision 9168d0d.

| Scenario | Metric | Original | Branch-aware |
| -------- | ------ | -------: | -----------: |
| LogValue/Linear/Depth32 | ns/op | 381896 | 172767 |
| LogValue/Linear/Depth32 | B/op | 260384 | 220808 |
| LogValue/Linear/Depth32 | allocs/op | 2411 | 725 |
| LogValue/Attrs/Count64 | ns/op | 12881 | 17260 |
| LogValue/Attrs/Count64 | B/op | 17192 | 26272 |
| LogValue/Attrs/Count64 | allocs/op | 45 | 59 |

The branch-aware renderer improved deep linear rendering but
introduced additional costs for attribute-rich error contexts.

Multi-error rendering before and after the architecture change
was not uniformly equivalent in diagnostic completeness.

The original renderer could leave child representation to the
logging handler. The new renderer captures independent structured
branch diagnostics directly.

For the nested aggregate fixture, the output comparison reported:

| Structural measure | Original | Branch-aware |
| ------------------ | -------: | -----------: |
| Indexed branches | 2 | 10 |
| Message fields | 2 | 10 |
| Cause fields | 1 | 2 |
| Stack traces | 2 | 10 |
| Stack frames | 8 | 48 |

Serialized byte counts were sensitive to temporary worktree paths.

The increased nested aggregate cost must therefore be interpreted
in the context of additional diagnostic output rather than as an
isolated regression in equivalent JSON encoding.

#### Allocation and Profiling Assessment

CPU and allocation profiles identified several principal costs:

| Area | Finding |
| ---- | ------- |
| Attribute capture | Incremental growth of captured attribute slices |
| Attribute filtering | Temporary filtered slices and subsequent output copying |
| Context selection | Repeated merging of nested linear contexts |
| Stack representation | Allocation of structured stack frame values |
| Structural snapshot | Per-render structural capture and diagnostic storage |

Targeted optimizations were selected according to measured costs
and implementation complexity.

No pooling, global cache, or additional runtime dependency was
introduced.

#### Targeted Optimization Decisions

| Optimization | Decision |
| ------------ | -------- |
| OPT-01: Bounded slice preallocation | Implemented |
| OPT-02: Direct attribute appending | Implemented |
| OPT-03: Context merge optimization | Not required for current acceptance |
| OPT-04: Stack representation changes | Deferred |
| OPT-05: Snapshot optimization | Not required for current acceptance |

OPT-01 preallocates attribute capture slices within the existing
local and global capture budgets.

OPT-02 appends filtered user attributes directly to the rendering
output and preallocates bounded output slices.

The optimizations retain branch isolation, attribute ordering,
reserved-key filtering, defensive ownership, and diagnostic output.

Three additional tests validate direct attribute appending,
destination preservation, reserved attributes, and empty input.

Further optimizations were not pursued after the measured allocation
targets were exceeded.

#### Final Performance Acceptance

The final comparison used the following revisions:

- Before: f1d791e.
- After: 859eb7a.

Measurement environment:

| Parameter | Value |
| --------- | ----- |
| Platform | Linux AMD64 |
| CPU | Intel Xeon Platinum 8370C |
| Go | 1.26.12 |
| Python | 3.13.18 |
| GOMAXPROCS | 1 |
| Benchmark CPU | 1 |
| Duration | 500 ms per benchmark |
| Repetitions | 5 per revision |
| Measurement order | Alternating revisions |
| Benchmark scenarios | 43 |
| Total measurement records | 430 |

The benchmark matrix includes error construction, context extraction,
direct LogValue rendering, and full JSON handler rendering.

##### Direct LogValue Rendering

| Scenario | B/op before | B/op after | Change |
| -------- | ----------: | ---------: | -----: |
| Simple/New | 2664 | 2616 | -1.8% |
| Simple/Wrap | 3240 | 3080 | -4.9% |
| Simple/With | 2992 | 2816 | -5.9% |
| Linear/Depth4 | 8016 | 6256 | -22.0% |
| Linear/Depth8 | 20552 | 13800 | -32.9% |
| Linear/Depth16 | 65064 | 41096 | -36.8% |
| Linear/Depth32 | 220808 | 144232 | -34.7% |
| Multi/Width2 | 8464 | 7600 | -10.2% |
| Multi/Width8 | 31264 | 27808 | -11.1% |
| Multi/Width32 | 126176 | 112352 | -11.0% |
| Multi/Nested | 40464 | 36656 | -9.4% |
| Attrs/Count4 | 3976 | 3128 | -21.3% |
| Attrs/Count16 | 9440 | 6128 | -35.1% |
| Attrs/Count64 | 26272 | 17328 | -34.0% |

##### JSON Rendering

| Scenario | B/op before | B/op after | Change |
| -------- | ----------: | ---------: | -----: |
| Simple/New | 3832 | 3784 | -1.3% |
| Simple/Wrap | 4408 | 4248 | -3.6% |
| Simple/With | 4160 | 3984 | -4.2% |
| Linear/Depth4 | 9410 | 7649 | -18.7% |
| Linear/Depth8 | 21948 | 15195 | -30.8% |
| Linear/Depth16 | 66472 | 42499 | -36.1% |
| Linear/Depth32 | 306486 | 229897 | -25.0% |
| Multi/Width2 | 11202 | 10338 | -7.7% |
| Multi/Width8 | 42077 | 38620 | -8.2% |
| Multi/Width32 | 323142 | 309314 | -4.3% |
| Multi/Nested | 53521 | 49712 | -7.1% |
| Attrs/Count4 | 5145 | 4296 | -16.5% |
| Attrs/Count16 | 10610 | 7297 | -31.2% |
| Attrs/Count64 | 27445 | 18499 | -32.6% |

##### Allocation Target Acceptance

| Scenario | Target B/op | Measured B/op | Result |
| -------- | ----------: | ------------: | ------ |
| LogValue/Simple/New | 2664 | 2616 | Pass |
| LogValue/Attrs/Count64 | 21017 | 17328 | Pass |
| LogValue/Linear/Depth32 | 176646 | 144232 | Pass |

All 28 rendering scenarios reduced median allocated bytes and
allocation counts.

All 15 construction and context extraction scenarios retained
their previous median allocation costs.

No allocation regression was observed in the 43 measured scenarios.

##### Execution Time Assessment

| Scenario | ns/op before | ns/op after | Change |
| -------- | -----------: | ----------: | -----: |
| LogValue/Attrs/Count64 | 18583 | 13552 | -27.1% |
| LogValue/Linear/Depth32 | 173920 | 135607 | -22.0% |
| JSON/Attrs/Count64 | 31139 | 26040 | -16.4% |
| JSON/Linear/Depth32 | 290982 | 231721 | -20.4% |

Eleven scenarios showed complete separation of observed execution
time ranges in favor of the optimized revision.

All scenarios with increased median execution times retained
overlapping observed time ranges.

No material timing regression was established by this measurement.

The observed ranges do not constitute a formal statistical
significance test.

Allocated bytes per operation describe allocation volume rather
than retained memory, peak memory, or total process memory.

The measurements are environment-specific and do not establish
universal throughput, latency, or scaling guarantees.

#### Diagnostic Output Equivalence

All 14 rendering fixtures were compared between f1d791e and 859eb7a.

The comparison normalized only the outer log timestamp and
temporary worktree prefixes in stack source paths.

The normalized JSON representations retained messages, attribute
values, field ordering, causes, branch indices, stack functions,
stack line numbers, and diagnostic fields.

The comparison rejected duplicate JSON object keys in the measured
fixtures.

| Assessment | Result |
| ---------- | ------ |
| Rendering fixtures | 14 |
| Equivalent normalized outputs | 14 |
| Failed comparisons | 0 |

This confirms diagnostic output equivalence for the measured
optimization fixtures.

It does not establish universal equivalence for arbitrary external
providers, mutable attribute values, or dynamic LogValuer output.

#### Integrated Local Validation

The complete canonical quality gate passed at implementation
revision 859eb7a, with validation performed before the local commit.

| Quality gate | Result |
| ------------ | ------ |
| Infrastructure | Pass |
| Formatting | Pass |
| Code | Pass |
| Tests | Pass |
| Security | Pass |
| Documentation | Pass |

The complete gate finished in 49 seconds.

Additional validation results:

| Assessment | Result |
| ---------- | ------ |
| Total statement coverage | 95.4% |
| Extended lint issues | 0 |
| Python tooling tests | 7 passed |
| Reachable Go vulnerabilities | 0 |
| Package-level vulnerabilities | 0 |
| Module-level vulnerability findings | 1 |
| Dependency pin changes during optimization | None |

These results describe the validated implementation checkpoint.
The final documentation changes require their own integrated gate.

#### Hosted Cross-platform Acceptance

Hosted acceptance completed successfully on 2026-12-11.

Accepted revision: `dcdec7d140f79a3e7f365b904cb384810d9f14fb`.

Evidence: [GitHub Actions CI run 48824294865](https://github.com/DaniDeer/go-logx/actions/runs/48824294865).

| Platform or gate | Result |
| ---------------- | ------ |
| Canonical Quality Gate (Linux AMD64) | Pass |
| Native Linux ARM64 | Pass |
| Native macOS ARM64 | Pass |
| Native Windows AMD64 | Pass |

All four hosted CI jobs completed successfully.

The final local documentation quality gate also passed all six
canonical checks in 51 seconds.

GLX-05.7 implementation, documentation, performance assessment,
and native cross-platform acceptance are complete.

These results apply to the accepted revision and do not constitute
overall release acceptance.

#### Remaining Limitations

- The module-level vulnerability finding remains subject to
  reassessment and a future toolchain decision.
- Stack path privacy and optional sanitization remain open.
- Maximum-depth nested attribute group performance has not been
  measured as a separate benchmark matrix.
- External provider execution is not sandboxed.
- Dynamic user attributes may exceed the renderer's static
  capture and reserved-key contracts.
- Compatibility with additional external error libraries requires
  explicit validation.

The local structured error implementation and performance targets
are accepted for the measured scope.

This checkpoint does not constitute overall release acceptance.

### GLX-05.8 - Component Integration and Consumer Experience

Local acceptance completed on 2026-12-11.

#### Example Portfolio

The executable example portfolio was consolidated from ten to seven
examples, reducing its combined source, test, documentation, and
module metadata footprint from 2,729 to 1,483 lines (45.7%).

| Example | Validated usage pattern |
| ------- | ----------------------- |
| `basic` | Logger configuration, output formats, file output, cleanup |
| `attributes` | Groups, merging, precedence, error context extraction |
| `build-info` | Default attributes and linker-injected build metadata |
| `context-logger` | Scoped logger propagation and context isolation |
| `multi-error` | Independent error branches and shared operation context |
| `pkg-errors` | External stack normalization and origin preservation |
| `http-service` | Request correlation, diagnostics, and service lifecycle |

All 173 recorded functional example assertions passed.

The functional checks were executed during development. They are
acceptance evidence, not a separately versioned automated test suite.

Redundant examples and obsolete usage patterns were removed.
No production library APIs, dependencies, or toolchain pins changed.

#### Public API Component Integration

Three permanent external-package tests were added in
`logx/component_integration_test.go`.

| Test | Contract |
| ---- | -------- |
| Factory | Logger configuration, enrichment, context, attributes, errors, and file output |
| MultiHandler | Consistent structured error trees across text and JSON handlers |
| Concurrent | Independent logger scopes and shared immutable error trees |

The focused integration suite passed ten race-enabled repetitions.
The concurrent scenario verified 2,560 JSON records across two
independent handlers over those repetitions.

The complete logx regression suite passed three race-enabled
repetitions. Focused linting reported zero issues.

#### HTTP Lifecycle Acceptance

The consolidated HTTP example validates:

- Graceful shutdown with admitted active handlers.
- Forced connection closure and cooperative request cancellation.
- Handler completion before shutdown returns.
- Rejection of new handler work after shutdown begins.
- Safe public error responses and credential exclusion from logs.
- Request correlation and independent console/file level filtering.
- Complete delivery of expected file records after graceful cleanup.

The focused active-handler lifecycle suite passed ten race-enabled
repetitions. The complete HTTP regression suite passed three
race-enabled repetitions.

The previous forced-shutdown validation finding is resolved for
the cooperative, non-streaming handlers demonstrated by this example.

#### Acceptance Boundaries

Waiting for non-cooperative HTTP handlers is not independently
time-bounded. Forced process termination and arbitrary streaming
or upgraded connections are outside the demonstrated guarantees.

Concurrent sink closure, logger initialization and cleanup failure
contracts, file durability, stack path privacy, and remaining
security findings require separate acceptance.

The canonical local Nix flake checks passed for the consolidated
implementation. Native hosted acceptance was subsequently completed
as part of the final GLX-05 checkpoint.

### GLX-05.9 - Integrated Architecture Acceptance

Local architecture acceptance completed on 2026-12-11.

The GLX-05 architecture review, component remediation, structured
error implementation, public API integration, and consumer example
consolidation are complete within their defined scope.

Acceptance evidence includes:

- Component-level behavioral and ownership contracts.
- Standard slog handler conformance and concurrent dispatch.
- Bounded branch-aware error rendering and external stack integration.
- Reproducible performance assessment and diagnostic equivalence checks.
- Public API component integration and functional example acceptance.
- Cooperative HTTP handler lifecycle and graceful logger cleanup.
- Successful canonical local quality checks.

Hosted acceptance of revision `dcdec7d` covered the completed
GLX-05.7 implementation on Linux AMD64, Linux ARM64, macOS ARM64,
and Windows AMD64.

The subsequent GLX-05.8 implementation passed local and hosted
acceptance as part of the final GLX-05 checkpoint.

#### Final Hosted Acceptance

Hosted CI acceptance completed on 2026-12-11.

- Revision: `31ec4934454cf9b6776bf67270e97d1fc4d27579`
- Workflow: CI
- Run: [48829179478](https://github.com/DaniDeer/go-logx/actions/runs/48829179478)
- Workflow conclusion: success

| Quality gate | Result |
| ------------ | ------ |
| Canonical Linux AMD64 | PASS |
| Native Linux ARM64 | PASS |
| Native macOS ARM64 | PASS |
| Native Windows AMD64 | PASS |

All four hosted jobs completed successfully on the exact published
revision. GLX-05 architecture acceptance is complete.

This acceptance does not resolve outstanding contracts assigned to
GLX-06 through GLX-09 or constitute overall release acceptance.

#### Remaining Work Allocation

| Milestone | Remaining contracts and validation |
| --------- | ---------------------------------- |
| GLX-06 | Logger initialization, cleanup semantics, concurrent sink lifecycle, file sink integration |
| GLX-07 | Optional trace and span correlation |
| GLX-08 | Stack privacy, capture policy, resource efficiency, security reassessment |
| GLX-09 | Coverage threshold enforcement and complete release acceptance |

Outstanding findings remain open until their intended contracts
have been implemented and validated.

No additional remediation of the existing file sink implementation
is planned before GLX-06 unless a newly identified finding requires it.

Local GLX-05 acceptance does not constitute overall release acceptance.

### GLX-06 - Internal Sink Architecture

Local component implementation and focused acceptance completed
on 2026-12-11. The standalone go-filesink migration remains open.

The implementation establishes dependency isolation, synchronized
component lifecycle, explicit resource ownership, and bounded failure
observation.

#### Logger Factory Finding Reassessment

| Finding | Status | Resolution or remaining work |
| ------- | ------ | ---------------------------- |
| LF-01 | Open | Actual file acquisition remains lazy with Lumberjack. |
| LF-02 | Locally resolved | Backend close is attempted after a flush failure. |
| LF-03 | Locally resolved | Managed sink serializes backend write and close. |
| LF-04 | Locally resolved | Repeated and concurrent cleanup preserves the completed result. |
| LF-05 | Locally resolved | Lifecycle manager attempts all registered cleanup actions. |
| LF-06 | Open | Public file sink configuration and maintenance policy remain pending. |
| LF-07 | Resolved | Empty configuration remains a valid no-op logger. |
| LF-08 | Locally resolved | Bounded observation and public diagnostic snapshots. |
| LF-09 | Open | Buffering and durability remain backend-specific. |
| LF-10 | Locally resolved | Explicit ownership and terminal managed file lifecycle. |

Local resolution does not establish replacement-backend or native
platform acceptance.

#### Component Validation

The checkpoint adds 89 test functions across the internal components
and logger factory, excluding table-driven subtests.

| Package | Added test functions | Statement coverage |
| ------- | -------------------: | -----------------: |
| internal/console | 4 | 100.0% |
| internal/filesink | 17 | 94.9% |
| internal/lifecycle | 14 | 100.0% |
| internal/observation | 24 | 100.0% |
| logx | 30 | 98.8% |

Coverage values are the reported package-level measurements after
integrated concurrent acceptance. Consolidated library coverage
remains subject to the canonical quality gate.

Acceptance evidence includes:

- Instance-local backend acquisition and defensive typed-nil rejection.
- Short-write normalization without implicit retries.
- Flush and close failure aggregation.
- Concurrent managed file delivery and terminal resource closure.
- Reverse-order resource release, registration rejection, and rollback.
- Borrowed console ownership and independent sink filtering.
- Saturating per-sink error counters and bounded retained error identities.
- Shared diagnostic state across derived handlers.
- Public diagnostic snapshots during and after cleanup.
- Persistent cleanup results with historical runtime failure evidence.

The final focused integrated concurrency suite passed 100 repetitions
with race detection enabled.

Its two concurrent delivery stress scenarios exercised 409,600 logging
attempts and 204,800 diagnostic snapshot reads across those repetitions.

The active-write and concurrent-cleanup scenarios exercised 2,400
concurrent cleanup invocations across the 100-repetition suite.

Combined factory and diagnostic acceptance passed ten repetitions.
The complete root-module regression suite passed three race-enabled
repetitions. Focused linting reported zero issues.

No module dependency or locked toolchain changes were introduced.

#### Test Synchronization Qualification

An initial integrated active-write test timed out because synctest.Wait
cannot establish durable blocking for mutex acquisition.

The test was corrected using channel barriers and a bounded real-time
observation window. No production synchronization code was changed.

The corrected active-write test passed 100 focused repetitions and
the subsequent 100-repetition integrated concurrency suite.

The negative premature-cleanup assertion is timing-based and is not
a deterministic proof covering every scheduler interleaving.

#### Public Compatibility

NewWithDiagnostics is an additive API. New, Config, and Cleanup retain
their existing signatures.

Cleanup now reports bounded historical runtime delivery errors even
when resource release succeeds. Consumers must account for this
intentional behavioral extension.

Diagnostic snapshots describe historical failures, not immediate
resource health. They are independently consistent per component
rather than globally atomic.

Observation adds no implicit retries, workers, callbacks, network
services, or external dependencies.

#### Remaining Integration and Release Blockers

- Replacement of the transitional Lumberjack adapter.
- Actual filesystem initialization failure acceptance and LF-01 unskipping.
- Explicit configuration, maintenance, retention, compression, and
  synchronization policy for go-filesink.
- Compatibility assessment of existing files and rotated archives.
- Integrated acceptance using the replacement backend.
- Canonical quality gates and native hosted validation of the new revision.
- Reassessment of resource efficiency, security, and release criteria.

The internal architecture checkpoint does not close GLX-06 or
establish overall release readiness.

### GLX-06.1 - Accepted File Sink Integration Architecture

The accepted target architecture is defined in [Architecture](architecture.md).

The integration uses the published and independently qualified
go-filesink v0.3.0 release.

go-logx owns logging behavior and logger-level resource ownership.
go-filesink exclusively owns file sink behavior and its internal
resource lifecycle.

The following acceptance requirements apply to the replacement-backend
integration. Architecture approval does not establish implementation
or release acceptance.

#### Functional Acceptance Criteria

| ID | Acceptance requirement |
| -- | ---------------------- |
| ACC-01 | Public configuration, defaults, explicit zero values, validation, and configuration ownership |
| ACC-02 | Successful factory initialization, disabled logger behavior, and initialization rollback |
| ACC-03 | Eager filesystem acquisition and removal of deferred LF-01 test skips |
| ACC-04 | Native slog semantics, independent filtering, and complete structured file records |
| ACC-05 | Append, rotation, retention, and compression through the backend |
| ACC-06 | Manual and managed maintenance with observable maintenance failures |
| ACC-07 | Independent handler, buffered delivery, and maintenance histories with concurrent diagnostic access |
| ACC-08 | Explicit Flush, Sync, Rotate, and Maintain operations with preserved backend errors |
| ACC-09 | Idempotent cleanup, backend-owned worker termination, final delivery, and error aggregation |
| ACC-10 | Concurrent logging, file control, diagnostic access, and cleanup |
| ACC-11 | Bounded resources without redundant buffers, workers, or backend synchronization |
| ACC-12 | Removal of Lumberjack and exclusion of third-party backend types from the public API |
| ACC-13 | Reproducible performance and resource-efficiency qualification |
| ACC-14 | Native platform qualification, including Linux and Windows |
| ACC-15 | Complete canonical quality gates and required hosted checks |
| ACC-16 | Consistent architecture, public GoDoc, README, documentation site, and examples |

Integration tests qualify the logging-to-backend boundary rather than
reimplementing the standalone go-filesink qualification suite.

Missing backend capabilities must be addressed through separately
approved consumer-driven backend maintenance.

#### Performance and Resource Acceptance

| ID | Acceptance requirement |
| -- | ---------------------- |
| PERF-01 | No redundant file delivery buffer in go-logx |
| PERF-02 | No additional delivery or maintenance workers |
| PERF-03 | No redundant backend write or close synchronization |
| PERF-04 | Configuration-bounded pending payload and metadata, and bounded retained diagnostic references |
| PERF-05 | Reproducible comparison with the transitional Lumberjack integration |
| PERF-06 | Comparison of direct record and buffered record delivery |
| PERF-07 | Complete record integrity across rotation and graceful cleanup |
| PERF-08 | Investigation of reproducible performance regressions before acceptance |

Performance measurements must distinguish buffered acknowledgment
from completed file delivery and include final delivery costs.

Report benchmark revisions, environment, workload, throughput,
ns/op, B/op, allocs/op, and relevant limitations.

The initial default buffer capacity of 8 KiB and delivery delay of
one second were subject to performance qualification.

On 2026-12-16, GLX-06.7 architectural approval changed the default
buffer payload capacity to 32 KiB (32,768 bytes), based on consumer
performance and resource qualification.

The delivery delay of one second and all other default policies
remain unchanged. Explicit policies retain their existing semantics
and are not merged with defaults.

The approved capacity is a consumer-specific engineering tradeoff,
not a universal performance recommendation or a process-memory bound.

Changes to accepted defaults require explicit architectural approval.

#### Implementation Sequence

| Milestone | Scope |
| --------- | ----- |
| GLX-06.1 | Architecture consolidation and acceptance contracts |
| GLX-06.2 | Public configuration API, defaults, and validation |
| GLX-06.3 | go-filesink adapter and removal of redundant backend infrastructure |
| GLX-06.4 | Diagnostic snapshots and explicit file control operations |
| GLX-06.5 | Logger factory integration, resource ownership, and cleanup |
| GLX-06.6 | Integrated regression tests, examples, and Lumberjack removal |
| GLX-06.7 | Delivery integrity, rotation, performance, and resource qualification |
| GLX-06.8 | Canonical quality gates and native hosted qualification |
| GLX-06.9 | Final integrated acceptance |

Each milestone must preserve the accepted responsibility boundaries.

No milestone may claim implementation or qualification evidence
that has not yet been established.

Development follows the repository's protected-main, feature-branch,
pull-request, and declarative-first engineering requirements.

GLX-06 remains open until the functional, performance, security,
documentation, and native platform acceptance requirements are met.

### GLX-06.6 - Integrated Implementation Checkpoint

The replacement file sink integration is implemented as of
2026-12-15. Complete GLX-06 acceptance remains pending.

This historical checkpoint records the implementation and local
validation evidence established on the GLX-06 integration feature
branch as of 2026-12-15.

Its implementation status and remaining qualification items
describe that checkpoint, not the current integration status.
Subsequent qualification evidence is recorded below.

#### Implementation Status

| Milestone | Status |
| --------- | ------ |
| GLX-06.1 | Architecture and acceptance contracts established |
| GLX-06.2 | Public configuration and default policy implemented |
| GLX-06.3 | go-filesink v0.3.0 adapter implemented |
| GLX-06.4 | Diagnostic snapshots and file control implemented |
| GLX-06.5 | Factory integration and cleanup implemented |
| GLX-06.6 | Integrated regression and documentation migration in progress |
| GLX-06.7 | Pending |
| GLX-06.8 | Pending |
| GLX-06.9 | Pending |

#### Established Validation Evidence

Local validation completed on Linux AMD64 with the canonical
development toolchain.

| Validation | Result |
| ---------- | ------ |
| Library build | Passed |
| Internal file sink adapter race tests | Passed |
| Internal file sink adapter statement coverage | 100.0% |
| Integrated logx package race tests | Passed |
| Root-module build | Passed |
| Root-module race regression | Passed, one repetition |
| Public FileControl qualification | Passed, 3 tests and 16 subtests |
| Standalone pkg-errors example build | Passed |
| Markdown linting | Passed, 20 files, zero errors |
| Local documentation links | Passed, 56 valid links |
| Strict Zensical build | Passed |
| Bundled Mermaid runtime and notices | Passed |
| Generated-site links | Passed, 695 valid links |

The standalone pkg-errors example module contains no test files.
Its build establishes compilation compatibility rather than
independent functional test coverage.

The documentation evidence above predates this checkpoint update.

#### Logger Factory Finding Reassessment

The following reassessment supplements the historical internal
sink architecture checkpoint.

| Finding | Current evidence |
| ------- | ---------------- |
| LF-01 | Eager acquisition implemented; previously deferred tests enabled and passed locally |
| LF-02 | Backend-owned final delivery and resource release integrated |
| LF-03 | Write and close synchronization delegated to go-filesink |
| LF-04 | Concurrent cleanup result preservation passed locally |
| LF-05 | Shared lifecycle manager retained; regression passed |
| LF-06 | Explicit configuration and maintenance policy implemented |
| LF-07 | Disabled logger contract passed locally |
| LF-08 | Independent diagnostic histories implemented and tested locally |
| LF-09 | Explicit buffering and synchronization policies implemented |
| LF-10 | Backend-owned terminal lifecycle integrated and tested locally |

These results do not establish final closure of findings requiring
additional native, performance, or backend integration evidence.

#### Responsibility Boundary

The integration delegates file acquisition, record delivery,
buffering, scheduling, maintenance, synchronization, rotation,
retention, compression, and resource release to go-filesink.

The transitional ManagedSink implementation and Lumberjack adapter
have been removed from the production implementation.

The logger retains responsibility for handler composition,
configuration translation, handler failure observation, diagnostic
translation, and logger-level resource ownership.

No additional file delivery infrastructure has been introduced.

#### Remaining Qualification

- Root-module dependency cleanup and Lumberjack removal.
- Complete integrated regression after dependency cleanup.
- Real-backend file control and concurrent lifecycle qualification.
- Integrated delivery integrity, rotation, retention, and compression.
- Integrated maintenance and buffered delivery diagnostics.
- Performance comparison and bounded resource qualification.
- Public API documentation consistency.
- Canonical quality gates and security reassessment.
- Native platform qualification and required hosted checks.
- Final GLX-06 acceptance review.

At this checkpoint, the initial default file policy remained
unchanged and subject to performance qualification.

The subsequent GLX-06.7 qualification records the approved
change to a 32 KiB default buffer capacity.

This checkpoint does not establish release readiness or authorize
publication.

### GLX-06.7 - Functional Integration Qualification

The functional integration suite qualifies go-logx against the
published go-filesink v0.3.0 backend through the public logger API.

#### Established Validation Evidence

| Qualification | Result |
| ------------- | ------ |
| Real-backend FileControl and lifecycle | Passed, 100 race-enabled repetitions |
| Direct and buffered record integrity | Passed, 20 race-enabled repetitions |
| Rotation integrity | 42,000 records verified across initial and repeated tests |
| Compression and decompressed record integrity | Passed |
| Count, age, and byte retention | Passed |
| Manual and scheduled maintenance | Passed |
| Maintenance suite | Passed, 20 race-enabled repetitions |
| Concurrent logging, controls, and diagnostics | Passed, 100 race-enabled repetitions |
| Timed buffered delivery | Passed |
| Concurrent cleanup and control operations | Passed |
| Active logging during cleanup | Passed, 100 race-enabled repetitions |
| Final delivery failure aggregation | Passed with a deterministic test backend |
| Consolidated integration suite | Passed |
| Root-module race regression | Passed, three repetitions |
| Formatting and code quality gates | Passed |

#### Concurrency and Record Integrity

The repeated concurrent record integrity test verified 51,200
records, 12,800 diagnostic snapshots, and 6,400 file control
invocations.

The active-logging-during-cleanup stress test exercised 102,400
regular delivery attempts across 100 repetitions.

Successfully accepted records were fully delivered. Rejected
records remained distinguishable from accepted records, and
post-cleanup observations did not change completed cleanup results.

These results establish evidence for the observed executions,
not every possible scheduler interleaving.

#### Diagnostic Qualification Boundaries

The deterministic final delivery failure test verifies diagnostic
capture after backend closure, preservation of error causes through
errors.Is and errors.As, overlapping failure observations, and
stable cleanup results.

Actual maintenance and buffered delivery filesystem failures have
not been reproduced at the consumer integration boundary.

These failure paths retain their standalone go-filesink
qualification evidence. Consumer-side diagnostic translation and
aggregation are qualified using deterministic test backends.

No additional production fault-injection interfaces or duplicated
backend mechanisms have been introduced.

Real-backend failure qualification remains a documented limitation
for the final acceptance review.

#### Responsibility and Scope

The initial functional qualification added five test files
without changing production code, dependencies, or the default
file policy accepted at that time.

Subsequent performance and resource qualification informed the
approved default buffer capacity change documented below.

Timed delivery and maintenance tests use bounded observation
windows. They do not establish scheduling or latency guarantees.

The following sections record subsequent qualification evidence.
The current acceptance status is maintained in the final
acceptance assessment and remaining acceptance requirements.

#### File Delivery Performance Qualification

Performance measurements compare the transitional Lumberjack
integration with the go-filesink v0.3.0 integration through the
public logger API.

Production revisions:

| Implementation | Revision |
| --- | --- |
| Transitional Lumberjack | `78ed6ec2cd70903882e862194bd5a8a0e5bb31e8` |
| go-filesink integration | `826e24c8cec4c1e257e2d64696b27e0a8ff22eea` |

The workload fixture was shared across revisions. Revision-specific
factory fixtures accommodated the different public configuration APIs.

The workload source SHA-256 was
`600557b46fa83c7213fa251cb4a24b0d47c0982ca222a317ff46fdc77b466ae9`.

The measurements used Go 1.26.12 on Linux AMD64, an Intel Xeon
Platinum 8370C processor, and a development environment with two
available logical CPUs.

Each principal comparison used five alternating measurement rounds,
10,000 records per scenario, and GOMAXPROCS values of one or two.
Payload sizes were 128, 1,024, and 4,096 bytes.

Payload sizes do not represent complete encoded JSON record sizes.

The timed workload includes logger initialization, record production,
and final cleanup. Output validation checks the expected record count,
message, and payload outside the timed measurement.

Completed delivery must not be interpreted as producer-only
acknowledgment latency or guaranteed durable storage latency.
The benchmark does not independently identify every record.

##### Completed Delivery Time

The following values are median ns/op. Each cell reports the
Lumberjack baseline followed by the go-filesink candidate.

| Buffer | CPU | 128 B | 1 KiB | 4 KiB |
| --- | ---: | ---: | ---: | ---: |
| Direct | 1 | 1657 / 16023 | 4709 / 16637 | 14586 / 26758 |
| Direct | 2 | 1819 / 13846 | 4630 / 15935 | 15335 / 25989 |
| 8 KiB | 1 | 1704 / 2017 | 5846 / 5888 | 15717 / 27112 |
| 8 KiB | 2 | 1685 / 2018 | 4670 / 7090 | 13867 / 26008 |
| 32 KiB | 1 | 1888 / 1637 | 4536 / 3633 | 16251 / 12510 |
| 32 KiB | 2 | 1931 / 1646 | 4688 / 4425 | 13381 / 12870 |
| 64 KiB | 1 | 1733 / 1538 | 4673 / 3428 | 15964 / 10535 |
| 64 KiB | 2 | 1785 / 1516 | 4539 / 3701 | 17407 / 11350 |

Each comparison has its own measured baseline. Values from different
comparison runs must not be treated as paired samples.

Relative changes in median execution time:

| Buffer | CPU | 128 B | 1 KiB | 4 KiB |
| --- | ---: | ---: | ---: | ---: |
| Direct | 1 | +867.0% | +253.3% | +83.4% |
| Direct | 2 | +661.2% | +244.2% | +69.5% |
| 8 KiB | 1 | +18.4% | +0.7% | +72.5% |
| 8 KiB | 2 | +19.8% | +51.8% | +87.6% |
| 32 KiB | 1 | -13.3% | -19.9% | -23.0% |
| 32 KiB | 2 | -14.8% | -5.6% | -3.8% |
| 64 KiB | 1 | -11.3% | -26.6% | -34.0% |
| 64 KiB | 2 | -15.1% | -18.5% | -34.8% |

Direct record delivery exhibited reproducible additional cost
across all six payload and CPU combinations. The observed execution
time ranges did not overlap with their respective legacy baselines.

The 32 and 64 KiB candidates achieved lower median execution times
than their respective legacy baselines in all tested combinations.

Several buffered comparison ranges overlapped. These results do
not establish statistical significance or universal superiority.

##### Completed Delivery Throughput

Throughput is derived from median ns/op as 1,000,000,000 divided
by the measured time per operation.

Representative CPU=1 candidate throughput, rounded to the nearest
thousand records per second:

| Buffer | 128 B | 1 KiB | 4 KiB |
| --- | ---: | ---: | ---: |
| Direct | 62000 | 60000 | 37000 |
| 8 KiB | 496000 | 170000 | 37000 |
| 32 KiB | 611000 | 275000 | 80000 |
| 64 KiB | 650000 | 292000 | 95000 |

These are aggregate benchmark rates including final cleanup,
not individual record latency measurements.

##### Allocation Characterization

Median allocation results for CPU=1:

| Buffer | Payload | Legacy B/op | Candidate B/op | Legacy allocs/op | Candidate allocs/op |
| --- | --- | ---: | ---: | ---: | ---: |
| Direct | 128 B | 17 | 544 | 1 | 4 |
| Direct | 1 KiB | 17 | 544 | 1 | 4 |
| Direct | 4 KiB | 17 | 544 | 1 | 4 |
| 8 KiB | 128 B | 17 | 33 | 1 | 1 |
| 8 KiB | 1 KiB | 17 | 93 | 1 | 1 |
| 8 KiB | 4 KiB | 17 | 545 | 1 | 4 |
| 32 KiB | 128 B | 17 | 30 | 1 | 1 |
| 32 KiB | 1 KiB | 17 | 41 | 1 | 1 |
| 32 KiB | 4 KiB | 17 | 98 | 1 | 1 |
| 64 KiB | 128 B | 17 | 38 | 1 | 1 |
| 64 KiB | 1 KiB | 17 | 40 | 1 | 1 |
| 64 KiB | 4 KiB | 17 | 65 | 1 | 1 |

Allocation counts and cumulative allocated bytes do not represent
retained heap or maximum process memory.

The larger native buffers reduce per-record allocation costs
for larger encoded records without introducing another buffer
in go-logx.

##### Measurement Provenance

The principal comparison artifacts are:

| Buffer | CPU=1 | CPU=2 |
| --- | --- | --- |
| Direct | `compare.lhY3i17J` | `compare.CgLAarCp` |
| 8 KiB | `compare.2dFEAgix` | `compare.qk4mR1oM` |
| 32 KiB | `compare.6adViXhF` | `compare.e8nRCE8Y` |
| 64 KiB | `compare.Jq2xFtlo` | `compare.9QO2lOKu` |

The generated artifacts reside under `dist/benchmark/`.
They are local measurement artifacts, not tracked release assets.

Historical environment files contain literal newline escape
sequences in some metadata fields. The recorded revisions,
buffer selections, workload hash, and measurement summaries
remain identifiable.

The historical comparison harness did not explicitly record
the managed-policy environment parameter. Managed configuration
comparisons are identified by their separately retained measurement
protocols. Missing metadata is not reconstructed as verified fact.

The corrected harness records buffer and managed parameters
explicitly for revision-specific factory comparisons.

#### Buffer Capacity Decision

Additional same-revision comparisons evaluated managed file
policies with different native record buffer capacities.

The following median execution times are in ns/op.
Each candidate is compared with its own 8 KiB reference.

| Candidate | CPU | Payload | 8 KiB | Candidate | Change |
| --- | ---: | --- | ---: | ---: | ---: |
| 32 KiB | 1 | 128 B | 1999 | 1721 | -13.9% |
| 32 KiB | 1 | 1 KiB | 5910 | 3648 | -38.3% |
| 32 KiB | 1 | 4 KiB | 26613 | 12543 | -52.9% |
| 32 KiB | 2 | 128 B | 2327 | 1643 | -29.4% |
| 32 KiB | 2 | 1 KiB | 6798 | 4837 | -28.8% |
| 32 KiB | 2 | 4 KiB | 30366 | 13386 | -55.9% |
| 64 KiB | 1 | 128 B | 2486 | 1531 | -38.4% |
| 64 KiB | 1 | 1 KiB | 6267 | 3934 | -37.2% |
| 64 KiB | 1 | 4 KiB | 29104 | 10802 | -62.9% |
| 64 KiB | 2 | 128 B | 2295 | 1578 | -31.2% |
| 64 KiB | 2 | 1 KiB | 6866 | 3863 | -43.7% |
| 64 KiB | 2 | 4 KiB | 34437 | 13428 | -61.0% |

The managed candidate measurements are retained in
`dist/benchmark/managed-buffer-candidates.txt` and their
associated comparison directories:

| Comparison | CPU=1 | CPU=2 |
| --- | --- | --- |
| 8 vs. 32 KiB | `compare.zEKVa1KG` | `compare.s5A5qBFz` |
| 8 vs. 64 KiB | `compare.8NJw08ZG` | `compare.gKPYjNdF` |

A separate buffer sensitivity investigation included 16 KiB
and demonstrated the workload-dependent benefit of increasing
native buffer capacity.

The performance advantage is particularly relevant when encoded
JSON records exceed half of an 8 KiB buffer and therefore cannot
be grouped two at a time within that capacity.

On 2026-12-16, explicit architectural approval selected 32 KiB
as the new go-logx default payload buffer capacity.

The decision balances:

- Completed-delivery performance.
- Per-record allocation cost.
- Configured per-sink payload capacity.
- Retained heap observed under representative test workloads.
- Existing backend ownership and safety contracts.

The 32 KiB default increases configured payload capacity by
24 KiB per file sink relative to the initial 8 KiB default.

This is not a bound on the increase in total heap or process
memory, because boundary metadata and other allocations are
separate resource components.

The 64 KiB candidate offers additional throughput benefits in
some workloads but doubles configured payload capacity relative
to the approved 32 KiB default.

The 8 KiB and 64 KiB configurations remain available through
explicit policies.

The one-second delivery delay and all other default policies
remain unchanged. No backend version, record safety mechanism,
public configuration API, worker ownership, or synchronization
contract changed.

The decision is specific to the go-logx consumer and does not
establish an optimal or universal go-filesink default.

#### Approved Default Policy Qualification

The production change is limited to the default buffer payload
capacity in `DefaultFilePolicy`.

The existing backend configuration mapping test initially rejected
the changed production value against its independent 8 KiB
expectation. The observed backend configuration confirmed that
all other mapped default values remained unchanged.

The independent expectation was then updated to 32 KiB and
a complete public default policy contract test was added.

| Qualification | Result |
| --- | --- |
| Complete default policy contract | Passed |
| Independent default policy values | Passed |
| Implicit default backend mapping | Passed |
| Explicit zero-value policy | Passed |
| Explicit 8 KiB policy | Passed |
| Explicit custom policy | Passed |
| Configuration ownership | Passed |
| Independent backend instances | Passed |
| Backend acquisition and failure handling | Passed |

The focused contract and backend regression selection passed
three race-enabled repetitions, comprising 30 top-level test
executions and their associated subtests.

Explicit policies are captured without merging default values.

#### Managed Production Timer Qualification

The opt-in production timer suite exercised the real go-filesink
v0.3.0 backend through the public logger API.

Four scenarios were qualified:

- Implicit default policy selected through a nil policy.
- Explicit managed 8 KiB buffer.
- Explicit managed 32 KiB buffer.
- Explicit managed 64 KiB buffer.

The implicit default scenario does not override the buffer or
any other policy field.

All four scenarios passed three race-enabled repetitions,
for a total of twelve successful scenario executions.

| Qualification | Result |
| --- | --- |
| Timed buffered delivery without explicit flush | 12/12 passed |
| Scheduled maintenance without explicit maintenance invocation | 12/12 passed |
| Archive compression and decompressed integrity | 12/12 passed |
| Active record integrity after cleanup | 12/12 passed |
| Absence of observed diagnostic failures | 12/12 passed |
| Repeated successful cleanup | 12/12 passed |

Observed timer ranges:

| Configuration | Delivery, ms | Scheduled compression, s |
| --- | --- | --- |
| Implicit default | 1016.5-1018.0 | 60.054-60.056 |
| 8 KiB | 1012.1-1017.2 | 60.030-60.098 |
| 32 KiB | 1015.0-1018.2 | 60.056-60.057 |
| 64 KiB | 1012.3-1017.6 | 60.027-60.100 |

The complete race-enabled execution took 361.425 seconds
with two subtests executing concurrently.

Delivery was observed using 20 ms polling intervals and
maintenance using 100 ms polling intervals.

The delivery observation window was the configured delay
plus five seconds. The maintenance observation window was
the configured interval plus fifteen seconds.

These are observed completion times under the tested
environment, not hard scheduling or delivery guarantees.

The immediate empty-file assertion is also subject to
process scheduling and does not establish a general
minimum delivery latency.

The complete public policy contract and independent backend
configuration mapping tests establish the effective default
configuration. The real-backend timer test qualifies the
behavior of the implicit default selection.

#### Worker and Lifecycle Resource Qualification

The opt-in worker qualification observes backend delivery and
maintenance worker stack signatures through the Go runtime
goroutine profile.

The qualification covers the following configurations:

| Configuration | Expected backend workers |
| --- | ---: |
| No file sink | 0 |
| Direct delivery | 0 |
| Buffered delivery without timers | 0 |
| Timed delivery only | 1 |
| Scheduled maintenance only | 1 |
| Managed delivery and maintenance | 2 |

The initial process-wide goroutine-count approach was replaced
with targeted backend worker observation because unrelated
runtime goroutines made the global baseline unreliable.

The corrected qualification passed both its isolated and
combined resource qualification executions.

| Execution | Repetitions | Lifecycle cycles |
| --- | ---: | ---: |
| Isolated worker qualification | 3 | 180 |
| Combined resource qualification | 3 | 180 |
| Total | 6 | 360 |

All observed worker counts matched the expected configuration.

No matching backend delivery or maintenance workers remained
after the qualified cleanup operations.

The observation depends on the worker stack signatures of the
qualified go-filesink version. It is not a general proof of the
absence of every possible goroutine leak.

The integration does not introduce independent delivery or
maintenance workers.

#### Heap Footprint Characterization

The opt-in footprint qualification evaluates independent managed
logger instances with explicit native buffer capacities.

The scenario matrix combines:

- Buffer capacities of 8, 32, and 64 KiB.
- Instance counts of 1, 8, and 32.
- A workload of 128 records with 4,096-byte payloads per instance.

The measurements characterize process-wide live heap allocation
after garbage collection at baseline, idle, loaded, and closed
observation points.

Public logger results remain referenced during the closed
observation to characterize resource release independently of
collecting the complete public result.

| Execution | Repetitions | Scenarios | Logger instances |
| --- | ---: | ---: | ---: |
| Isolated footprint qualification | 5 | 45 | 615 |
| Combined resource qualification | 3 | 27 | 369 |
| Total | 8 | 72 | 984 |

All scenarios passed with race detection enabled.

The largest scenarios exercised 32 independent managed logger
instances and 64 matching backend workers.

No matching backend workers remained after cleanup.

Representative median heap differences from the isolated
five-repetition qualification, with 32 logger instances:

| Buffer per instance | Configured payload, KiB | Loaded heap delta, KiB | Closed heap delta, KiB |
| --- | ---: | ---: | ---: |
| 8 KiB | 256 | 263.1 | 52.5 |
| 32 KiB | 1024 | 1117.0 | 57.8 |
| 64 KiB | 2048 | 2145.7 | 59.6 |

The combined three-repetition qualification independently
produced the following median observations for 32 instances:

| Buffer per instance | Loaded heap delta, KiB | Closed heap delta, KiB |
| --- | ---: | ---: |
| 8 KiB | 265.6 | 59.5 |
| 32 KiB | 1116.1 | 60.3 |
| 64 KiB | 2147.4 | 57.9 |

The observations support the expected relationship between
configured buffer capacity, instance count, and loaded heap.

The substantially smaller closed heap differences support
release of backend buffer resources during cleanup, even while
the public logger results remain referenced.

The measurements are process-wide heap differences, not
isolated accounting of every allocation attributable to a sink.

Runtime activity, garbage collection, allocator behavior, and
measurement noise can influence the observed differences.

Configured payload capacity, retained boundary metadata,
transient allocations, live heap, and resident process memory
are distinct quantities.

These measurements do not establish peak heap, RSS, or a
universal maximum per-sink memory requirement.

The explicitly qualified 32 KiB configuration provides resource
evidence for the subsequently approved default capacity.

#### Benchmark Infrastructure Qualification

The comparison tooling supports reproducible measurements
across revisions with incompatible public logger factory APIs.

The shared workload fixture is copied into both isolated
Git worktrees. Revision-specific factory fixtures translate
the workload into the appropriate public API.

The tooling explicitly controls buffer and managed-policy
environment parameters for each comparison revision.

For revision-specific factory comparisons, measurement
metadata includes the selected policies, source revisions,
workload and factory hashes, and environment information.

The infrastructure qualification included:

| Qualification | Result |
| --- | --- |
| Canonical shell formatting | Passed |
| Bash syntax validation | Passed |
| ShellCheck | Passed |
| Python benchmark analysis tests | 7/7 passed |
| Infrastructure quality gate | Passed |
| Direct benchmark factory smoke test | Passed |
| Managed benchmark factory smoke test | Passed |
| Isolated worktree comparison smoke test | Passed |
| Alternating measurement order | Passed |
| Environment metadata inspection | Passed |
| Workload and factory hash recording | Passed |
| Temporary worktree cleanup | Passed |
| Original working tree preservation | Passed |

The end-to-end comparison smoke test used the same production
revision, 826e24c, for both isolated worktrees.

It compared direct delivery with an explicit managed
8 KiB policy using two alternating rounds, three payload
sizes, and 100 records per scenario.

All twelve measured benchmark samples passed their output
validation.

The corrected environment artifact records:

| Parameter | Before | After |
| --- | --- | --- |
| Buffer capacity | 0 | 8192 |
| Managed policy | 0 | 1 |
| Production revision | 826e24c | 826e24c |

The smoke-test artifact directory is
`dist/benchmark/compare.Fbu8iDBy`.

Both factory fixture hashes were
`bd705a0dbdd3b13a687bb4ff2bbda3dc6b0d3e51d3719be91049d40805fcb55c`.

The shared workload fixture hash was
`600557b46fa83c7213fa251cb4a24b0d47c0982ca222a317ff46fdc77b466ae9`.

All temporary worktrees were removed after the comparison.

Short smoke measurements exhibited substantial timing
variation. They qualify the measurement infrastructure
and are not accepted performance baselines.

The benchmark fixture does not establish individual record
identity or replace the separate functional integrity suite.

#### Consumer-Driven Backend Performance Investigation

GFS-M01 investigated the additional direct record delivery
cost observed during GLX-06.7.

The investigation was conducted separately in go-filesink
without changing production code or accepted safety contracts.

The research checkpoint was independently reviewed,
preserved in a documentation commit, and pushed to a dedicated
research branch on 2026-12-16.

| Research artifact | Reference |
| --- | --- |
| Backend research base | `4058ab68b10a6dd4b54844604649541f764a002a` |
| Research checkpoint commit | `d70fedad07730d825ca197f38b33e18ca8c1f2b8` |
| Research checkpoint tree | `2b4fb2d13039d255623e375cb8e4baf6c5707397` |
| Research document | [M01-CHECKPOINT.md](https://github.com/DaniDeer/go-filesink/blob/d70fedad07730d825ca197f38b33e18ca8c1f2b8/M01-CHECKPOINT.md) |

The verified document SHA-256 is
`6ae0bf84d51c93ef1afe2c94e15fd6caaf5512f5419f7802e15679737b770532`.

The original reviewed patch was independently reconstructed
and compared byte-for-byte with the committed document.

The checkpoint is preserved on the remote research branch.
The remote commit and tree identities were independently confirmed.

The research commit has not been merged into main, tagged,
or incorporated into a backend release.

##### Backend Performance Findings

The backend investigation found no general direct-stream
regression in its comparison with go-filesink v0.2.0.

Direct record mode has additional safety-related costs that
are not present in the same form in direct stream mode.

The investigated record path verifies active handle identity,
published path identity, file size, and ownership conditions
required for safe record delivery and rollback.

A backend allocation profile attributed the measured
allocation volume as follows:

| Allocation source | Share |
| --- | ---: |
| File.Stat | 40.91% |
| Path Lstat | 39.20% |
| Path conversion | 18.68% |
| Other allocations | 1.21% |

Native record buffering can amortize these verification
costs when multiple records fit into a delivery batch.

The backend measurements used a different processor,
filesystem, and runtime resource environment from the
GLX-06.7 consumer measurements.

They explain relevant backend costs but do not independently
reproduce the complete consumer workload.

##### Configuration-Bounded Metadata

The backend qualification establishes that pending payload
and the number of record boundary entries are configuration
bounded.

For nonempty accepted units, the maximum logical number of
boundary entries cannot exceed the configured byte capacity.

The theoretical one-byte-unit case on a 64-bit platform
illustrates the distinction between payload and metadata:

| Buffer capacity | Boundary entry payload | Combined logical capacity |
| --- | ---: | ---: |
| 8 KiB | 64 KiB | 72 KiB |
| 32 KiB | 256 KiB | 288 KiB |
| 64 KiB | 512 KiB | 576 KiB |

These figures describe logical payload and boundary entry
storage. They exclude slice capacity overhead, allocator
overhead, worker state, diagnostics, transient allocations,
and other runtime resources.

They are not guaranteed allocated-heap or process-memory
ceilings.

The backend investigation also identified expensive repeated
partial-consumption behavior in a synthetic compaction
benchmark.

That experiment does not establish a bottleneck in the
successful consumer delivery workload.

##### Research Disposition

No production backend optimization is approved by this
checkpoint.

The existing record identity, rollback, and fail-stop
contracts remain mandatory.

The approved 32 KiB go-logx default uses existing native
buffering capabilities without changing backend semantics.

The go-filesink v0.3.0 dependency remains unchanged.

Independent reproduction of the complete GLX-06.7 consumer
workload remains a deferred research activity.

The research checkpoint does not activate deferred backend
issues, authorize a new backend release, or replace native
platform and storage failure qualification.

#### Performance and Resource Acceptance Assessment

The following assessment records the GLX-06.7 qualification
evidence without preempting final integrated acceptance.

| Contract | Assessment |
| --- | --- |
| PERF-01 | No redundant delivery buffer identified in the integration implementation |
| PERF-02 | Backend worker ownership and observed lifecycle counts qualified |
| PERF-03 | No redundant backend write or close synchronization identified |
| PERF-04 | Configuration-bound evidence established for payload and boundary count; final assessment pending |
| PERF-05 | Repeated legacy comparison evidence established; historical metadata limitations documented |
| PERF-06 | Direct and native buffered delivery comparisons established |
| PERF-07 | Record integrity across rotation and graceful cleanup functionally qualified |
| PERF-08 | Reproducible regressions investigated; final acceptance disposition pending |

The integration preserves the accepted separation of logger
and backend responsibilities.

The logger does not introduce a second file delivery buffer,
independent delivery scheduling, maintenance scheduling,
or redundant backend synchronization.

The direct record delivery regression is documented rather
than hidden by buffered acknowledgment measurements.

The approved default capacity addresses the observed
consumer performance tradeoff through existing backend
configuration.

No safety verification mechanism has been weakened to
improve benchmark results.

PERF-04 remains subject to final confirmation of the
configuration-bound resource contracts, including retained
diagnostic references.

The empirical heap measurements complement the backend
resource contracts but do not establish universal memory
ceilings.

PERF-08 remains subject to explicit final acceptance of the
remaining direct record delivery costs and documented
measurement limitations.

#### Local Canonical Quality Gate Qualification

On 2026-12-16, the complete canonical local quality gate
orchestration passed on the GLX-06 integration feature branch
after implementation of the approved 32 KiB default capacity.

The qualification used the repository's Nix-pinned development
environment with Go 1.26.12, Nix 2.36.0, and Linux AMD64.

The canonical command was:

`nix develop --no-update-lock-file --command ./scripts/verify-all.sh`

| Quality gate | Result | Duration |
| --- | --- | ---: |
| Infrastructure | Passed | 17 s |
| Formatting | Passed | 1 s |
| Code | Passed | 17 s |
| Tests | Passed | 21 s |
| Security | Passed | 16 s |
| Documentation | Passed | 15 s |
| Total | 6/6 passed | 87 s |

The infrastructure gate included seven successful Python
benchmark analysis tests, Nix validation, shell validation,
and GitHub Actions workflow validation.

Module integrity, build validation, native and Windows static
analysis, and extended linting passed without reported issues.

The root-module race-enabled regression passed three repetitions.
Combined statement coverage across the configured root-module
production packages was 97.4 percent.

The external example and integration modules passed their
applicable code, test, and vulnerability checks.

Native Linux and Windows-targeted vulnerability analysis
reported no vulnerabilities at the time of qualification.

These results describe the analyzed source, dependency graph,
target platforms, and vulnerability information available
during the execution. They do not establish the absence of
all possible security defects.

Documentation validation passed Markdown linting, local link
validation, the strict Zensical site build, Mermaid runtime
and notice verification, and generated-site link validation.

The expected dirty-tree warning occurred because qualification
was performed before the local qualification commit.

The previously completed opt-in resource and production timer
qualifications remain separate evidence. They were not repeated
during this routine canonical execution.

This local qualification does not replace native Windows
execution, required hosted checks, or final GLX-06 acceptance.

A subsequent documentation-only validation passed after
recording the canonical qualification results, including the
commit-pinned GFS-M01 research reference.

#### Remaining Acceptance Requirements

The GLX-06.7 qualification evidence includes functional
integration, completed-delivery performance, resource
characterization, default policy contracts, production
timers, and benchmark infrastructure qualification.

The approved default capacity is implemented as 32 KiB.
All other default policies remain unchanged.

Remaining work includes:

- Final review of the complete qualification record.
- Final configuration-bound diagnostic retention assessment.
- Explicit disposition of remaining performance regressions.
- Native Linux and Windows qualification.
- Required hosted checks.
- Review of real-backend diagnostic failure limitations.
- Final GLX-06 integrated acceptance.

Independent reproduction of the complete consumer workload
within the backend research environment remains deferred.

It is not a prerequisite for preserving the current consumer
qualification evidence or completing the local documentation
checkpoint.

GLX-06 remains open until its acceptance requirements have
been satisfied or explicitly resolved through the established
architectural approval process.

This record does not establish release readiness or authorize
publication.

### GLX-06.8 - Native Platform Qualification

#### Initial Hosted Qualification

The initial hosted qualification ran against PR #4 with the
following revision identities:

| Reference | Revision |
| --- | --- |
| Feature head | `8a47352c2efcc61be65423058a45d3492b8b173b` |
| Base | `78ed6ec2cd70903882e862194bd5a8a0e5bb31e8` |
| Synthetic merge | `417c8105503bbeb92d6dd5cb6e88c8e2814ef995` |

The initial [hosted workflow](https://github.com/DaniDeer/go-logx/actions/runs/49771885958)
reported the following results:

| Hosted qualification | Result |
| --- | --- |
| Canonical Quality Gate | Passed |
| Native Linux ARM64 | Passed |
| Native Windows AMD64 | Passed |
| Minimum Go 1.26.2 compatibility | Passed |
| Native Darwin ARM64 | Failed |
| GitHub Pages deployment | Skipped as expected |

The Darwin job passed dependency verification, native build,
and static analysis but failed during race-enabled regression.

File acquisition failed with the error
`open /var: invalid argument`.

The failure was reproduced across all three regression
repetitions.

#### Darwin Acquisition Root Cause

The go-filesink v0.3.0 acquisition implementation rejects
symbolic links in parent path components and at the active file.

On Darwin, temporary test directories may be exposed through
the symbolic directory alias /var.

The consumer tests passed these unresolved temporary paths
to the backend, which rejected them according to its
existing acquisition contract.

The go-filesink qualification record documents a previous
Darwin fixture failure of the same kind and its correction
using filepath.EvalSymlinks.

The consumer adapter continues to pass application filenames
to the backend without automatic symbolic link resolution.

#### Test Fixture Portability Correction

A shared internal test helper resolves symbolic components
of test-owned temporary directories.

Cleanup remains owned by the Go testing framework.

Fourteen test fixture calls were migrated to the shared
helper across nine test files.

The portable file delivery benchmark resolves its temporary
directory independently, outside the timed measurement.

This preserves compatibility with revision-specific
benchmark factories without introducing a dependency on
the new helper in historical production revisions.

Previously recorded benchmark hashes identify the historical
workload fixture, not the subsequently corrected fixture.

Public GoDoc and user documentation now describe the existing
backend filename requirements and application directory
ownership responsibilities.

No executable production behavior, backend dependency,
default policy, or acquisition security mechanism changed.

#### Focused Acquisition Regression

The public logger acquisition regression passed three
race-enabled repetitions.

| Qualification | Result |
| --- | --- |
| Existing file preservation | 3/3 passed |
| Directory as active file rejection | 3/3 passed |
| Regular file as parent rejection | 3/3 passed |
| Symbolic parent with existing target | 3/3 passed |
| Symbolic parent with missing target | 3/3 passed |

The symbolic parent regression verifies nil initialization
results, preservation of fs.ErrInvalid through errors.Is,
and rejected path context through errors.As.

It also verifies preservation of existing target contents
and absence of unintended target creation.

Windows may require additional privileges to create the
symbolic link fixture. A permission-related fixture skip
does not establish native symbolic link rejection evidence.

The backend adapter acquisition, invalid configuration,
and delivery tests passed three race-enabled repetitions,
including direct, buffered, and managed delivery.

A short managed 32 KiB benchmark smoke test passed all
three payload scenarios with output validation.

The smoke measurements do not replace the established
GLX-06.7 performance baselines.

#### Local Correction Qualification

The corrected test fixtures, acquisition regression, and
public path documentation passed all six canonical quality
gates on 2026-12-16.

The qualification used Go 1.26.12 and Nix 2.36.0 on Linux AMD64.

| Quality gate | Result | Duration |
| --- | --- | ---: |
| Infrastructure | Passed | 19 s |
| Formatting | Passed | 0 s |
| Code | Passed | 17 s |
| Tests | Passed | 20 s |
| Security | Passed | 15 s |
| Documentation | Passed | 10 s |
| Total | 6/6 passed | 81 s |

The complete race-enabled regression passed three repetitions.
Native and Windows static analysis passed without reported
lint findings.

Native and Windows-targeted vulnerability analysis reported
no vulnerabilities at the time of qualification.

Combined statement coverage was 97.2 percent.

The coverage scope now includes the internal test utility
package through the existing internal package pattern.
The aggregate percentage is therefore not directly comparable
with the preceding production-package composition.

No coverage configuration or acceptance threshold changed.

The local qualification does not replace native Darwin
execution or the remaining hosted checks.

#### Hosted Correction Qualification

The corrected integration passed the complete hosted
qualification on 2026-12-16.

| Reference | Revision |
| --- | --- |
| Feature head | `b05b73115e22e30349c85649012712993c8be185` |
| Base | `78ed6ec2cd70903882e862194bd5a8a0e5bb31e8` |
| Synthetic merge | `33d370d0c6aa66e66717b10f9c239969c89db976` |
| Qualified tree | `9e512f48c2e33e119afe5095a6ecd15dc74cd1b6` |

The [correction workflow](https://github.com/DaniDeer/go-logx/actions/runs/49775937445)
completed successfully.

| Hosted qualification | Result |
| --- | --- |
| Canonical Quality Gate | Passed |
| Native Linux ARM64 | Passed |
| Native Windows AMD64 | Passed |
| Native Darwin ARM64 | Passed |
| Minimum Go 1.26.2 compatibility | Passed |
| GitHub Pages deployment | Skipped as expected |

All five qualification jobs checked out the expected
synthetic merge revision.

The synthetic merge tree matches the feature head tree.

The canonical hosted job passed all six quality gates
in 88 seconds and reported 97.2 percent statement coverage.

Coverage artifact verification and upload passed.
Native and Windows-targeted vulnerability analysis
reported no vulnerabilities.

The corrected Darwin job passed dependency verification,
native build, static analysis, three race-enabled regression
repetitions, and external module verification.

Both previously failing packages, internal/filesink and
logx, passed native Darwin execution.

The original Darwin acquisition failure is resolved.

Native Windows regression passed. Non-verbose suite output
does not independently establish whether the symbolic link
fixture was executed or skipped for missing privileges.

No executable logger production behavior, backend dependency,
default policy, or acquisition security mechanism changed.

GLX-06.8 native platform qualification is accepted for
the identified revision.

#### Remaining Platform Qualification

Canonical local validation and hosted requalification passed.

The original Darwin failure was resolved and the corrected
integration passed native execution on all supported CI
platforms.

Final integrated acceptance and complete review remain pending.

The pull request remains in draft status.

A complete CodeRabbit review of the integration changes
is required before final merge authorization. A review
skipped because of draft status is not accepted evidence.

### GLX-06.9 - Final Integrated Acceptance

#### Acceptance Scope and Revision

On 2026-12-16, the owner accepted the integrated GLX-06
architecture, implementation, functional qualification,
performance disposition, resource contracts, and documented
failure qualification limitations.

The accepted implementation is identified by the following
revision identities:

| Reference | Revision |
| --- | --- |
| Feature head | `b05b73115e22e30349c85649012712993c8be185` |
| Qualified tree | `9e512f48c2e33e119afe5095a6ecd15dc74cd1b6` |
| Synthetic merge | `33d370d0c6aa66e66717b10f9c239969c89db976` |

The accepted implementation passed the complete
[hosted qualification](https://github.com/DaniDeer/go-logx/actions/runs/49775937445)
recorded in GLX-06.8.

This assessment supersedes the pending technical acceptance
items in the preceding historical qualification records.
Those records remain revision-specific evidence.

Final pull request review, verification of the final
documentation revision, merge authorization, and release
authorization remain separate requirements.

#### Architecture Contract Acceptance

| Contract | Final assessment |
| --- | --- |
| FS-D01 | Third-party file sink dependency isolated behind the internal adapter |
| FS-D02 | Internal backend interface restricted to required integration operations |
| FS-D03 | Backend acquisition injectable per factory invocation without mutable globals |
| FS-D04 | Internal configuration independent of third-party configuration types |
| FS-D05 | Acquired sink has one responsible resource owner |
| FS-D06 | Backend owns file operation synchronization and resource release |
| FS-D07 | Cleanup is idempotent and preserves its completed error result |
| FS-D08 | Test-only fakes provide deterministic fault injection |
| FS-D09 | Third-party backend types excluded from the public API |
| FS-D10 | Delivery, maintenance, and synchronization policies are explicit |

The integration preserves the accepted separation of
consumer and backend responsibilities.

The logger does not implement a second file delivery buffer,
delivery scheduler, maintenance scheduler, or redundant
backend write synchronization.

Lifecycle coordination remains distinct from backend operation
synchronization.

#### Performance Contract Acceptance

| Contract | Final assessment |
| --- | --- |
| PERF-01 | Accepted: no redundant consumer delivery buffer |
| PERF-02 | Accepted: no additional consumer delivery or maintenance workers |
| PERF-03 | Accepted: no redundant backend write or close synchronization |
| PERF-04 | Accepted: configuration-bounded payload and metadata, and bounded retained diagnostic references |
| PERF-05 | Accepted: repeated legacy comparison with documented provenance limitations |
| PERF-06 | Accepted: direct and buffered completed-delivery comparisons |
| PERF-07 | Accepted: functional record integrity across rotation and graceful cleanup |
| PERF-08 | Accepted: reproducible performance costs investigated and explicitly resolved by the owner |

The historical measurements and their limitations remain
documented in GLX-06.7.

Acceptance does not imply statistical equivalence across all
workloads, bounded individual record latency, universal
memory ceilings, or power-loss durability.

#### Configuration-Bounded Resource Contracts

The backend owns the pending payload buffer and write-unit
boundary metadata.

For a positive configured capacity B in bytes, the current
backend implementation limits payload backing-array capacity
to B bytes and boundary backing-array capacity to B entries.

Empty writes do not introduce boundary entries. Oversized
write units bypass the bounded pending buffer.

On a 64-bit platform, the theoretical combined capacity
of these two backing arrays is therefore at most 9B bytes.

For the accepted 32 KiB default, this represents 32 KiB
of payload capacity and up to 256 KiB of boundary metadata
capacity in the extreme small-write-unit case.

The resulting 288 KiB theoretical capacity is not a bound
on total heap usage, RSS, transient allocations, allocator
overhead, retained errors, or complete sink resources.

The empirical resource measurements in GLX-06.7 complement
these structural contracts.

#### Bounded Diagnostic Retention

The consumer and backend preserve four independent
diagnostic histories:

| Diagnostic domain | Owner | Retained error reference slots |
| --- | --- | ---: |
| Console delivery | go-logx | 2 |
| File handler delivery | go-logx | 2 |
| Buffered delivery | go-filesink | 2 |
| Maintenance | go-filesink | 2 |

Each history retains a saturating count and the first
and latest observed error.

Intermediate errors are represented by the count rather
than an accumulating error list.

The backend diagnostic histories are translated at the
consumer boundary without maintaining duplicate histories.

A public diagnostic snapshot contains eight error reference
slots across its four histories. This is not a bound on
all references retained by the complete logger.

Arbitrary error objects can retain additional objects and
error trees. Neither their transitive size nor snapshots
retained independently by applications have a universal
byte-level memory bound.

The public cleanup callback uses sync.OnceValue to preserve
one completed cleanup result.

Cleanup collects diagnostic evidence after resource release,
including failures observed during final buffered delivery.

The final cleanup composition contains at most one direct
resource cleanup branch and up to two direct branches for
each diagnostic history.

This bounds the direct cleanup composition to nine branches.
It does not bound the transitive size of the underlying
error trees or the formatted error messages.

Existing deterministic regression tests establish:

- Bounded retention across 1002 failed handler operations.
- Preservation of first and latest failure evidence.
- Exclusion of intermediate errors from cleanup evidence.
- Persistent successful and failed cleanup results.
- Exactly one backend close across repeated cleanup calls.
- Visibility of final buffered delivery failures.
- Preservation of error causes through standard Go error inspection.
- Independence of live post-cleanup diagnostics from the
  completed cleanup result.

These tests passed the applicable canonical and native
regression suites.

PERF-04 is accepted for the structural resource and diagnostic
retention contracts.

#### Owner-Approved Performance Regression Disposition

On 2026-12-16, the owner explicitly accepted the documented
additional costs of direct record delivery in exchange for
preserving the existing integrity and security guarantees.

The investigation identified costs associated with file
identity and state verification, record-oriented delivery,
and verified recovery from partial writes.

No safety verification mechanism is weakened to improve
benchmark results.

The approved 32 KiB default buffer capacity and the existing
one-second delivery scheduling objective remain unchanged.

All other default policies remain unchanged.

Direct and buffered delivery retain their distinct
acknowledgment and delivery semantics.

The accepted performance disposition does not claim that
the direct delivery regression has been eliminated.

Future backend performance optimization is not a GLX-06
release blocker.

The independent GFS-M01 research checkpoint remains
available at the
[accepted research revision](https://github.com/DaniDeer/go-filesink/blob/d70fedad07730d825ca197f38b33e18ca8c1f2b8/M01-CHECKPOINT.md).

Further backend research and implementation require separate
consumer-driven authorization.

PERF-08 is accepted.

#### Owner-Approved Failure Qualification Limitations

On 2026-12-16, the owner accepted the combined evidence
from existing go-filesink qualification, consumer fault
injection, and adapter verification.

The integration preserves backend diagnostic histories
without implementing an independent recovery mechanism.

Deterministic consumer tests establish error propagation,
domain isolation, final delivery failure visibility,
and persistent cleanup results.

Actual native storage failures during buffered delivery
and maintenance were not comprehensively reproduced at
the public go-logx consumer boundary.

Standalone backend storage-failure evidence does not
constitute complete consumer-level end-to-end fault evidence.

This limitation remains explicitly accepted for GLX-06
and must not be represented as comprehensive storage-failure
qualification.

#### Public API and Dependency Acceptance

The accepted public factory returns a Result and an error.

A successful result exposes the standard slog.Logger,
the cleanup callback, read-only diagnostic access,
and optional file controls.

Initialization failure returns a nil result.

The new factory and result model intentionally replace
the transitional proof-of-concept factory signatures.

This is an accepted breaking API change, not a fully
backward-compatible update.

The release documentation must describe the migration,
including configuration, cleanup, diagnostics, file
controls, default policies, and filename requirements.

The production file sink dependency is go-filesink v0.3.0.

The transitional Lumberjack dependency has been removed.
The existing google/uuid dependency and minimum supported
Go version 1.26.2 remain unchanged.

The dependency graph passed the applicable integrity
and vulnerability checks. Those checks do not establish
the absence of all security defects.

#### Final Default Policy Acceptance

The accepted default policy is:

| Policy | Default |
| --- | --- |
| Active file rotation threshold | 100 MiB |
| Completed archive count | 5 |
| Completed archive age | 30 days |
| Completed archive total bytes | Unlimited |
| Archive compression | Enabled |
| Maintenance interval | 1 minute |
| Buffer payload capacity | 32 KiB |
| Buffer delivery delay | 1 second |

Explicit policies remain independent and are not merged
with default policy fields.

The backend uses record-oriented delivery.

No additional policy changes are authorized by this
acceptance decision.

#### Native Platform and Security Evidence

GLX-06.8 established successful qualification on Linux AMD64,
Linux ARM64, Windows AMD64, and Darwin ARM64.

The minimum Go 1.26.2 compatibility job also passed.

The qualified canonical hosted run reported 97.2 percent
statement coverage and successful completion of all six
quality gates.

The Darwin temporary-path failure was corrected without
weakening acquisition security or changing executable
logger production behavior.

The native Windows suite passed. Non-verbose output does
not independently establish whether the symbolic link
regression fixture was executed or skipped because of
missing privileges.

#### Remaining Publication Requirements

The technical GLX-06.9 acceptance assessment is complete.

The following publication requirements remain open:

- Final documentation validation and publication of the
  acceptance record to the integration branch.
- Full CodeRabbit review of the integration changes.
- Assessment and resolution of actionable review findings.
- Verification of the final pull request revision and
  applicable required checks.
- Explicit owner merge authorization.
- Merged-main qualification.
- Separate release preparation and authorization.

A CodeRabbit review skipped because of draft status
does not satisfy the review requirement.

This record does not authorize merge, tagging, release,
or publication of a new library version.

### GLX-06 - Pull Request Review Remediation

#### Initial review identity and scope

The initial complete CodeRabbit review was performed on
2026-12-16 after pull request #4 transitioned from draft to
ready for review.

The review covered the full GLX-06 integration range:

| Reference | Revision |
| --- | --- |
| Base | `78ed6ec2cd70903882e862194bd5a8a0e5bb31e8` |
| Reviewed head | `b4d96cf3fc640a378e1b6ecc10218205cfc23e2c` |
| Qualified synthetic merge | `79156f3b89d2e23ac2a89eb2d29ff7a33678245c` |
| Qualified tree | `3794a71c29d69bf0f40d4a8870ca0357a876072c` |

Review evidence:

- [Pull request #4](https://github.com/DaniDeer/go-logx/pull/4)
- [Initial complete CodeRabbit review](https://github.com/DaniDeer/go-logx/pull/4#pullrequestreview-6369766632)
- [Initial review walkthrough and risk assessment](https://github.com/DaniDeer/go-logx/pull/4#issuecomment-7766912797)
- [Final pre-remediation hosted qualification](https://github.com/DaniDeer/go-logx/actions/runs/49778122723)

CodeRabbit selected 59 files for processing. Two dependency
checksum files were excluded by path filters, and four files
had no reviewable changes.

The review reported six minor inline findings and one minor
outside-diff finding. No major or critical findings were
reported.

The reported merge risk was low for the assessed changes.
The security architecture risk was also rated low, with
explicitly partial coverage.

These automated risk assessments supplement but do not
replace the architecture, security, lifecycle, and owner
acceptance requirements.

The GitHub review state was COMMENTED, not an approval.

The initial description warning was superseded by a passing
description check after the pull request description was
completed.

#### Findings disposition

All seven findings were independently checked against the
reviewed source and accepted for controlled remediation.

| ID | Finding | Correction |
| --- | --- | --- |
| CR-01 | Managed direct benchmark configuration | Clear delivery delay when buffer capacity is zero |
| CR-02 | Active-file-only benchmark verification | Require a bounded, fixed, rotation-free workload |
| CR-03 | Scheduling-sensitive timer assertion | Remove the assumption that the first read precedes timer delivery |
| CR-04 | Incomplete benchmark configuration provenance | Record buffer and managed settings without factory overrides |
| CR-05 | Stale qualification status | Align current documentation with completed technical qualification |
| CR-06 | Incompatible unversioned installation command | Pin the qualified development revision explicitly |
| CR-07 | Stale external integrations page | Document the implemented and qualified file backend adapter |

Review remediation is restricted to benchmark infrastructure,
test code, and documentation.

No production Go implementation, public API, dependency
version, or default file policy is changed.

The accepted 32 KiB default buffer capacity and all other
default policies remain unchanged.

#### Benchmark remediation qualification

The corrected benchmark factory supports direct delivery
with managed maintenance enabled.

A zero buffer capacity explicitly disables the delivery
delay without disabling managed maintenance.

The managed direct benchmark smoke test passed for all three
payload sizes with 100 iterations per scenario.

The shared file delivery benchmark now requires fixed
iteration counts from 1 through 10000.

This deliberately bounded workload preserves the
rotation-free active-file verification contract across
the historical Lumberjack and current go-filesink factories.

The maximum supported workload passed for all three payload
sizes with 10000 iterations per scenario using the managed
32 KiB buffer configuration.

All 30000 measured record deliveries passed the existing
record count, message, payload, and cleanup verification.

The following unsupported benchmark workloads were rejected
with the intended workload validation error:

- `-benchtime=30000x`.
- `-benchtime=500ms`.

The workload restriction does not replace the independently
qualified rotation and archive integrity integration tests.

The revised comparison script records the requested buffer
capacities and managed settings independently of optional
factory overrides.

An end-to-end comparison without factory overrides passed
using the following configuration:

| Parameter | Value |
| --- | --- |
| Before revision | `b4d96cf3fc640a378e1b6ecc10218205cfc23e2c` |
| After revision | `b4d96cf3fc640a378e1b6ecc10218205cfc23e2c` |
| Before buffer | 8192 |
| After buffer | 32768 |
| Before managed | 0 |
| After managed | 1 |
| Iterations | 100 |
| Rounds | 2 |
| CPU | 1 |
| Successful measurements | 12 |

All four configuration values were present in the generated
environment metadata.

The shared corrected benchmark workload fixture had SHA256:

`84d5246fa05451c5f39cd5c4b2a0421b7b15ad5a9380cf83ff935cf36b3510d7`

The local generated evidence directory was:

`dist/benchmark/compare.OIYbBQ5i`

A separate legacy compatibility comparison passed using the
historical Lumberjack base, the qualified go-filesink head,
and revision-specific factory fixtures.

That comparison used 100 iterations, two rounds, and one CPU.
All twelve measurements completed successfully, including
the corrected managed direct factory configuration.

Its local generated evidence directory was:

`dist/benchmark/compare.7incsRAl`

These comparisons used the corrected working-tree benchmark
fixture and comparison infrastructure.

Their recorded production revisions identify the isolated
worktree bases, not committed versions of the remediation
fixtures.

The measurements are infrastructure smoke evidence only.
They do not replace the accepted historical performance
baselines or establish new performance conclusions.

Generated benchmark artifacts remain local.

#### Production timer remediation qualification

The timer qualification test no longer assumes that its
first observation occurs before the scheduled delivery.

The configured delivery and maintenance policies, complete
record verification, compression checks, diagnostic checks,
and cleanup assertions remain unchanged.

An initial focused execution used a global test timeout of
90 seconds.

With two simultaneous subtests, the four one-minute
maintenance scenarios executed in two groups.

All four scenarios observed timed delivery. The global
timeout interrupted the second maintenance group before
its first maintenance interval elapsed.

This execution did not complete qualification.

The timeout was corrected without changing the test's
internal observation windows or production policies.

The successful focused requalification used:

```bash
LOGX_QUALIFY_PRODUCTION_TIMERS=1 \
    go test -mod=readonly \
    -race \
    -run '^TestFileManagedPolicyQualification$' \
    -count=1 \
    -parallel=2 \
    -timeout=3m \
    -v ./logx
```

All four scenarios passed.

| Scenario | Observed delivery | Observed compression |
| --- | --- | --- |
| Default | 1.001878 s | 60.032072 s |
| Buffer8KiB | 1.014997 s | 60.039896 s |
| Buffer32KiB | 1.002151 s | 60.030228 s |
| Buffer64KiB | 1.014697 s | 60.043699 s |

Total package test duration was 121.133 seconds.

No data races were reported.

The default scenario continued to use the actual nil-policy
factory path.

These measurements establish successful observation within
the qualification scope, not hard scheduling deadlines or
real-time delivery guarantees.

The earlier GLX-06.7 production timer qualification remains
valid historical evidence.

#### Documentation remediation

The current README, getting-started guide, and architecture
documentation now consistently describe completed technical
integrated qualification while retaining the separate
review, merge, and release authorization gates.

Historical qualification records remain unchanged.

The external integrations page identifies go-filesink v0.3.0
as a production dependency of the root module and distinguishes
the internal backend adapter from isolated external
error-package integration modules.

The development installation instructions explicitly pin:

```bash
go get github.com/DaniDeer/go-logx@b4d96cf3fc640a378e1b6ecc10218205cfc23e2c
```

This revision remains the documented development installation
reference until release preparation establishes an appropriate
published version.

#### External consumer qualification

The documented development revision was installed in an
isolated temporary Go module on 2026-12-16 using Go 1.26.12
on Linux AMD64.

The consumer disabled workspace resolution with
`GOWORK=off` and used the local Go toolchain.

No local module replacement was required.

The resolved module identities were:

| Module | Version |
| --- | --- |
| go-logx | `v0.0.0-20261216104245-b4d96cf3fc64` |
| go-filesink | `v0.3.0` |

The resolved go-logx module declared Go 1.26.2 as its
minimum Go version.

The module integrity values were:

- Module sum: `h1:B1ESAWKtxBJxfPGdVHQAOvibglVnKZoC6rAPI63YsnA=`.
- GoMod sum: `h1:rWrK39zK2QGQknhz8yv4ig7QGL12v+3HQMgHls0QsMc=`.

Module resolution, dependency tidying, module verification,
and external compilation with `-mod=readonly` passed.

The independent consumer successfully initialized the
public `New(Config) (*Result, error)` factory using the
default file policy.

It emitted a structured record through the standard logger,
completed cleanup twice without error, and verified the
complete JSON record persisted in the active file.

This qualification establishes compatibility of the
documented development installation and basic consumer
execution. It does not replace the complete integration
qualification.

#### Canonical remediation qualification

The complete local remediation scope passed canonical
verification on 2026-12-16.

The verification used the repository's Nix development
environment with Go 1.26.12 on Linux AMD64 and Nix 2.36.0.

The canonical command was:

```bash
nix develop --no-update-lock-file --command ./scripts/verify-all.sh
```

All six quality gates passed.

| Quality gate | Result | Duration |
| --- | --- | --- |
| Infrastructure | Passed | 21 s |
| Formatting | Passed | 1 s |
| Code | Passed | 25 s |
| Tests | Passed | 28 s |
| Security | Passed | 14 s |
| Documentation | Passed | 52 s |

Total canonical verification duration was 141 seconds.

The verification included:

- Nix flake and GitHub Actions validation.
- Bash syntax, ShellCheck, and shell formatting checks.
- All seven Python benchmark tooling tests.
- Go formatting, imports, dependency integrity, and build validation.
- Native and Windows-targeted static analysis.
- Extended linting with zero reported issues.
- Race-enabled regression and external module verification.
- Aggregate statement coverage of 97.2 percent.
- Native and Windows-targeted vulnerability analysis.
- Markdown linting of 20 files with zero errors.
- Strict Zensical documentation build.
- Local and generated-site link verification.
- Bundled Mermaid runtime and notice verification.

No vulnerabilities were reported by the configured Go
vulnerability checks.

The aggregate statement coverage remained unchanged from
the preceding qualified integration revision.

The canonical verification supplemented the previously
completed focused benchmark, production timer, and
external consumer remediation checks.

The pre-commit verification covered the remediation
working tree, not a subsequently published commit.

The final revision still requires hosted qualification
and CodeRabbit follow-up review.

#### Review remediation acceptance status

All seven initial CodeRabbit findings have been corrected
and individually validated.

The accepted architecture contracts, performance disposition,
real-backend failure qualification limitations, and production
default policies remain unchanged.

The remaining review and publication requirements are:

- Controlled local commit and publication of the correction.
- Hosted qualification of the resulting final revision.
- CodeRabbit follow-up review and findings disposition.
- Repository rule and final revision verification.
- Explicit owner merge authorization.

Merged-main qualification and release preparation remain
separate subsequent activities.

Technical remediation acceptance does not constitute
authorization to merge, tag, or publish a release.

### GLX-06 - Merged-main acceptance

#### Final review and owner authorization

All eight actionable CodeRabbit findings were corrected
and individually validated.

All seven inline review threads were automatically resolved.
The outside-diff finding was independently corrected and
accepted.

The final documentation-only correction was identified by
CodeRabbit as addressed in commit `ff26800`.

An additional automated incremental review was rate limited.
The owner accepted the completed review coverage, the
individually verified corrections, and the final hosted
qualification as sufficient.

The owner explicitly authorized a regular merge commit
for pull request #4 on 2026-12-16.

Release tagging and publication were not authorized by
that merge decision.

#### Controlled merge identity

Pull request #4 was merged on 2026-12-16 at 12:42:51 UTC.

| Reference | Revision |
| --- | --- |
| Merge commit | `5b5cff8d71000131511b12c4a17e9b3b27985d3a` |
| First parent | `78ed6ec2cd70903882e862194bd5a8a0e5bb31e8` |
| Second parent | `ff26800fa755c053e09fe39cd21e53a054c6e676` |
| Qualified tree | `6c1b3cf63160334821556a3de61fb5185bae7129` |

The actual merge tree matched the previously qualified
synthetic merge tree exactly.

All eight integration commits were preserved through
a regular merge commit.

The local main branch was synchronized through a
fast-forward operation.

Local and remote main identities matched, and the
working tree was clean.

#### Merged-main hosted qualification

The merged-main CI workflow was triggered by the push
to main for the actual merge commit.

| Qualification | Result |
| --- | --- |
| Canonical Quality Gate | Passed |
| Native Linux ARM64 | Passed |
| Native Windows AMD64 | Passed |
| Native Darwin ARM64 | Passed |
| Minimum Go 1.26.2 compatibility | Passed |
| GitHub Pages deployment | Passed |

All six canonical quality gates passed in 97 seconds.

Aggregate statement coverage remained at 97.2 percent.

The configured vulnerability checks reported no
vulnerabilities at the time of qualification.

The GitHub Pages documentation deployment completed
successfully.

Evidence:

- [GLX-06 pull request](https://github.com/DaniDeer/go-logx/pull/4)
- [Actual merge commit](https://github.com/DaniDeer/go-logx/commit/5b5cff8d71000131511b12c4a17e9b3b27985d3a)
- [Final pull request qualification](https://github.com/DaniDeer/go-logx/actions/runs/49796544067)
- [Merged-main qualification](https://github.com/DaniDeer/go-logx/actions/runs/49799276066)
- [Published documentation](https://danideer.github.io/go-logx/)

#### Final integrated acceptance

GLX-06 technical acceptance, review acceptance, merge
acceptance, and merged-main qualification are complete.

The accepted architecture contracts, production
implementation, public API, go-filesink v0.3.0 dependency,
and default file policies form the integration baseline.

The accepted buffer payload capacity remains 32 KiB.
All other accepted default policies remain unchanged.

Previously documented qualification limitations and
performance dispositions remain in effect.

Release preparation does not authorize additional
functional implementation changes.

Release qualification, explicit release authorization,
version tagging, and publication remain separate
subsequent activities.

### v0.1.0 - Release documentation decision

#### CR-R01 - Migration documentation requirement

The release preparation review identified a remaining
migration documentation requirement in the historical
GLX-06 public API acceptance record.

The repository owner explicitly approved removal of this
requirement for the initial v0.1.0 release on 2026-12-16.

The decision is based on the following facts:

- No earlier versioned go-logx release exists.
- No existing production consumers require migration
  from the transitional development API.
- The accepted breaking development API changes remain
  documented in the historical architecture and
  qualification records.

The initial release documentation describes the supported
public API and its operational contracts directly.

A separate migration guide is not required for v0.1.0.

This owner decision supersedes the migration documentation
requirement recorded under Public API and Dependency
Acceptance during GLX-06 integrated acceptance.

The historical acceptance record remains unchanged.

All other accepted architecture, implementation,
qualification, and release governance requirements
remain in effect.

Evidence:

- [Release preparation pull request](https://github.com/DaniDeer/go-logx/pull/5)
- [CodeRabbit review](https://github.com/DaniDeer/go-logx/pull/5#pullrequestreview-6371994270)
- [CR-R01 finding and owner decision](https://github.com/DaniDeer/go-logx/pull/5#discussion_r4946498886)
