# Performance Benchmarks

Reproducible performance measurements for go-logx.

Go benchmarks remain alongside their respective packages.
This directory contains optional measurement and analysis tooling.

## Requirements

- The repository's Nix-pinned development toolchain, including Go and Python 3.
- Bash, Git, and standard Linux command-line tools.
- No additional Go modules or Python packages.

Run the commands from the repository root, preferably inside
the configured development environment.

## Direct Benchmarks

```bash
GOMAXPROCS=1 go test -mod=readonly -run '^$' \
    -bench '^BenchmarkError' -benchmem \
    -benchtime=500ms -count=5 -cpu=1 ./errx/
```

Attribute merge benchmarks:

```bash
GOMAXPROCS=1 go test -mod=readonly -run '^$' \
    -bench '^BenchmarkMerge' -benchmem \
    -benchtime=500ms -count=5 -cpu=1 ./attr/
```

## Compare Revisions

```bash
./benchmark/compare.sh <before> <after>
```

The script compiles both revisions using an identical workload
fixture in isolated Git worktrees. Optional revision-specific factory
fixtures accommodate different public APIs.

Measurement rounds alternate between revisions.
The main working tree remains unchanged.

Defaults:

| Variable | Default |
| --- | --- |
| `BENCH_PACKAGE` | `./errx/` |
| `BENCH_SOURCE` | `errx/render_bench_test.go` |
| `BENCH_PATTERN` | `^BenchmarkError` |
| `BENCH_ROUNDS` | `5` |
| `BENCH_TIME` | `500ms` |
| `BENCH_CPU` | `1` |

Example:

```bash
BENCH_PATTERN='^BenchmarkErrorJSON' \
    ./benchmark/compare.sh <before> <after>
```

Both revisions must support the selected workload fixture,
either directly or through compatible revision-specific factories.

## File Delivery Benchmarks

The file delivery benchmark measures the public logger API against
the configured file backend, including logger initialization,
record production, and final cleanup.

The workload uses payload sizes of 128, 1,024, and 4,096 bytes.
Payload size is not the complete encoded JSON record size.

The file delivery benchmark is intentionally rotation-free.
It requires a fixed iteration count using `-benchtime=Nx`,
where N is between 1 and 10000.

Time-based automatic calibration and larger iteration counts
are rejected before measurement.

This workload restriction preserves the active-file verification
contract across the legacy Lumberjack and current go-filesink
implementations without changing either backend's production
rotation or retention policy.

Rotation and archive integrity are qualified separately through
functional integration tests.

Completed-delivery measurements include final cleanup costs.
Output validation is performed outside the timed measurement and
checks the expected record count, message, and payload.

This benchmark does not establish individual record identity,
producer latency distributions, durable storage latency, or
exactly-once delivery under arbitrary failure conditions.

### Direct execution

The factory accepts the following environment variables:

| Variable | Supported values | Default |
| --- | --- | --- |
| `BENCH_FILE_BUFFER` | 0, 8192, 16384, 32768, 65536 | 0 |
| `BENCH_FILE_MANAGED` | 0, 1 | 0 |

Managed mode selects `DefaultFilePolicy` and explicitly overrides
its buffer capacity with the selected benchmark value.

A zero buffer capacity also disables the delivery delay.
Managed maintenance remains enabled when selected independently
of buffered delivery.

For example, measure completed delivery using the managed policy
with a 32 KiB buffer:

```bash
BENCH_FILE_BUFFER=32768 BENCH_FILE_MANAGED=1 GOMAXPROCS=1 \
    go test -mod=readonly -run '^$' \
    -bench '^BenchmarkFileDelivery$' -benchmem \
    -benchtime=10000x -count=5 -cpu=1 ./logx
```

### Revision and configuration comparisons

The comparison script supports additional parameters for
revision-specific factory fixtures:

| Variable | Default |
| --- | --- |
| `BENCH_FACTORY_TARGET` | Unset |
| `BENCH_FACTORY_BEFORE` | Unset |
| `BENCH_FACTORY_AFTER` | Unset |
| `BENCH_BUFFER_BEFORE` | 0 |
| `BENCH_BUFFER_AFTER` | 0 |
| `BENCH_MANAGED_BEFORE` | 0 |
| `BENCH_MANAGED_AFTER` | 0 |

All three factory variables must be supplied together when
revision-specific factories are required.

For file delivery comparisons, explicitly set `BENCH_TIME`
to a supported fixed iteration count, such as `10000x`.
The generic time-based default is not supported by this
particular benchmark.

The shared workload fixture remains identical in both worktrees.
The factory fixtures may differ to accommodate incompatible public
APIs across revisions.

Example configuration comparison on the same production revision:

```bash
BENCH_PACKAGE='./logx' \
    BENCH_SOURCE='logx/file_delivery_bench_test.go' \
    BENCH_PATTERN='^BenchmarkFileDelivery$' \
    BENCH_FACTORY_TARGET='logx/file_delivery_factory_bench_test.go' \
    BENCH_FACTORY_BEFORE='logx/file_delivery_factory_bench_test.go' \
    BENCH_FACTORY_AFTER='logx/file_delivery_factory_bench_test.go' \
    BENCH_BUFFER_BEFORE=8192 \
    BENCH_BUFFER_AFTER=32768 \
    BENCH_MANAGED_BEFORE=1 \
    BENCH_MANAGED_AFTER=1 \
    BENCH_ROUNDS=5 \
    BENCH_TIME=10000x \
    BENCH_CPU=1 \
    ./benchmark/compare.sh HEAD HEAD
```

For the transitional Lumberjack comparison, select the legacy
production revision and use `benchmark/file_delivery_legacy.go.txt`
as the before factory fixture.

The script retains the workload and factory fixtures, their hashes,
measurement parameters, environment metadata, raw samples, and
summary results in the generated comparison directory.

Buffer and managed parameters describe the requested factory
configuration and are recorded even without factory overrides.
A legacy factory may not support these policies.

Run comparisons on equivalent storage and runtime environments.
Use the same toolchain, filesystem, CPU settings, workload, and
completed-delivery measurement boundary.

Short smoke tests qualify the measurement infrastructure but are
not accepted performance baselines.

### Resource and production timer qualification

The optional resource and production timer suites are explicitly
enabled and are not routine CI performance gates.

```bash
LOGX_QUALIFY_RESOURCES=1 \
    go test -race -run '^TestFileResourceQualification_' \
    -count=3 -v ./logx

LOGX_QUALIFY_PRODUCTION_TIMERS=1 \
    go test -race -run '^TestFileManagedPolicyQualification$' \
    -count=3 -v ./logx
```

Resource measurements characterize observed process heap changes
and backend worker lifecycles. Configured payload capacity is not
a bound on total allocated or resident process memory.

Production timer measurements use bounded observation windows
and do not establish hard scheduling or latency guarantees.

## Analyze Existing Measurements

```bash
python3 benchmark/summarize.py before.txt after.txt
```

The summary reports median execution time, allocated bytes,
allocation counts, relative changes, and observed time ranges.

## Profile Rendering

Use a benchmark binary generated by the comparison script:

```bash
./benchmark/profile.sh path/to/after.test attrs64 \
    '^BenchmarkErrorLogValue$/^Attrs$/^Count64$'
```

The default profiling duration is three seconds.
Override it using `PROFILE_TIME`.

CPU and allocation profiles are retained together with textual
pprof summaries.

## Compare Diagnostic Output

```bash
./benchmark/compare-output.sh <before> <after> Multi/Nested
```

The comparison reports JSON size, structural complexity,
indexed branches, messages, causes, and stack frames.

Different stack source paths may influence serialized byte counts.

## Measurement Guidelines

- Use identical workload fixtures and toolchains for both revisions.
- Exclude fixture creation from rendering measurements.
- Disable race detection and coverage during measurements.
- Avoid concurrent benchmark processes.
- Use medians and inspect measurement variability.
- Compare diagnostic output before interpreting changes in cost.
- Treat profiling timings separately from benchmark baselines.
- Do not weaken functional or resource-bound contracts for speed.

Measurements are environment-specific and do not establish
universal performance guarantees.

## Artifacts

Generated binaries, raw measurements, JSON records, summaries,
and profiling files are stored under `dist/benchmark/`.

Generated artifacts are not committed.

Benchmarks are run explicitly and are not part of routine CI
execution. Benchmark source code remains subject to the normal
repository quality gates.

See [the quality and qualification record](../docs/quality.md) for accepted performance findings
and release acceptance criteria.
