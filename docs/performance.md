# Performance

Benchmarks are run explicitly, not as routine CI gates. The harness records the production revision, environment, parameters, samples, and generated artifacts; it supports isolated revision comparisons and profiling.

Start with [`benchmark/README.md`](https://github.com/DaniDeer/go-logx/blob/main/benchmark/README.md). Do not compare benchmark values without matching toolchain, hardware, workload, and measurement boundaries. CI qualification is not a performance claim.
