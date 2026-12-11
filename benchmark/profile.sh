#!/usr/bin/env bash

set -euo pipefail

if [ "$#" -ne 3 ]; then
    printf 'Usage: %s <benchmark-binary> <name> <pattern>\n' "$0"
    exit 2
fi

repo="$(git rev-parse --show-toplevel)"
binary="$(realpath "$1")"
name="$2"
pattern="$3"

duration="${PROFILE_TIME:-3s}"
cpu="${BENCH_CPU:-1}"

if [ ! -x "$binary" ]; then
    printf 'Missing benchmark binary: %s\n' "$binary"
    exit 1
fi

if [[ ! "$name" =~ ^[a-zA-Z0-9_-]+$ ]]; then
    printf 'Invalid profile name\n'
    exit 2
fi

mkdir -p "$repo/dist/benchmark"

profile_dir="$(mktemp -d "$repo/dist/benchmark/profile.XXXXXXXX")"

printf '\n=== Profile: %s ===\n' "$name"

(
    cd "$profile_dir"

    GOMAXPROCS="$cpu" "$binary" \
        -test.run='^$' \
        -test.bench="$pattern" \
        -test.benchmem \
        -test.benchtime="$duration" \
        -test.count=1 \
        -test.cpu="$cpu" \
        -test.cpuprofile="$name.cpu.pprof" \
        -test.memprofile="$name.mem.pprof"
) | tee "$profile_dir/$name.bench.txt"

if ! grep -q '^Benchmark' "$profile_dir/$name.bench.txt"; then
    printf 'No benchmark matched the supplied pattern\n'
    exit 1
fi

{
    printf '\n=== CPU flat ===\n'

    go tool pprof -top -nodecount=20 \
        "$binary" "$profile_dir/$name.cpu.pprof"

    printf '\n=== CPU cumulative ===\n'

    go tool pprof -top -cum -nodecount=20 \
        "$binary" "$profile_dir/$name.cpu.pprof"

    printf '\n=== Allocated bytes ===\n'

    go tool pprof -top -alloc_space -nodecount=20 \
        "$binary" "$profile_dir/$name.mem.pprof"

    printf '\n=== Allocated objects ===\n'

    go tool pprof -top -alloc_objects -nodecount=20 \
        "$binary" "$profile_dir/$name.mem.pprof"

} | tee "$profile_dir/$name.summary.txt"

printf '\nProfile artifacts: %s\n' "$profile_dir"
