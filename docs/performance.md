# Performance

Benchmarks are run explicitly, not as routine CI gates. The harness records the production revision, environment, parameters, samples, and generated artifacts; it supports isolated revision comparisons and profiling.

Start with [`benchmark/README.md`](https://github.com/DaniDeer/go-logx/blob/main/benchmark/README.md). Do not compare benchmark values without matching toolchain, hardware, workload, and measurement boundaries. CI qualification is not a performance claim.

## File Delivery

File delivery is delegated to go-filesink. The logger does not
introduce a redundant delivery buffer or independent delivery and
maintenance workers.

The default file policy uses a 32 KiB payload buffer and a delivery
delay of one second.

This capacity was selected during GLX-06.7 as a balance between
completed-delivery performance and per-sink resource consumption.

Smaller explicit buffers remain available for resource-constrained
applications. Larger buffers may benefit workloads with larger
encoded records or sustained delivery pressure.

Buffering reduces the frequency of backend record verification
operations when multiple records fit into one delivery batch.
Direct record delivery retains the backend's safety checks.

Configured payload capacity does not include all boundary metadata,
worker state, transient allocations, or other process memory.

Select explicit policies according to the application's workload,
delivery latency requirements, and resource budget.

See [the qualification record](quality.md) for measured results,
architectural decisions, and remaining acceptance limitations.
