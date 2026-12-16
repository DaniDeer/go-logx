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

The accepted default buffer capacity of 8 KiB and delivery delay of
one second remain subject to performance qualification.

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

This checkpoint records the implementation and local validation
evidence established on the GLX-06 integration feature branch.
Earlier qualification records remain historical evidence.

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

The accepted default file policy remains unchanged and subject to
performance qualification.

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

The functional qualification adds five test files without changing
production code, dependencies, or the accepted default file policy.

Timed delivery and maintenance tests use bounded observation
windows. They do not establish scheduling or latency guarantees.

Performance, resource efficiency, canonical security validation,
native platform qualification, and final acceptance remain pending.
