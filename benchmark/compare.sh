#!/usr/bin/env bash

set -euo pipefail

if [ "$#" -ne 2 ]; then
    printf 'Usage: %s <before-revision> <after-revision>\n' "$0"
    exit 2
fi

repo="$(git rev-parse --show-toplevel)"
before_rev="$(git -C "$repo" rev-parse --verify "$1^{commit}")"
after_rev="$(git -C "$repo" rev-parse --verify "$2^{commit}")"

package="${BENCH_PACKAGE:-./errx/}"
source="${BENCH_SOURCE:-errx/render_bench_test.go}"
pattern="${BENCH_PATTERN:-^BenchmarkError}"
rounds="${BENCH_ROUNDS:-5}"
duration="${BENCH_TIME:-500ms}"
cpu="${BENCH_CPU:-1}"
factory_target="${BENCH_FACTORY_TARGET:-}"
factory_before="${BENCH_FACTORY_BEFORE:-}"
factory_after="${BENCH_FACTORY_AFTER:-}"
buffer_before="${BENCH_BUFFER_BEFORE:-0}"
buffer_after="${BENCH_BUFFER_AFTER:-0}"
managed_before="${BENCH_MANAGED_BEFORE:-0}"
managed_after="${BENCH_MANAGED_AFTER:-0}"

for managed in "$managed_before" "$managed_after"; do
    if [[ "$managed" != 0 && "$managed" != 1 ]]; then
        printf 'BENCH_MANAGED values must be 0 or 1\n'
        exit 2
    fi
done

if [[ ! "$rounds" =~ ^[1-9][0-9]*$ ]]; then
    printf 'BENCH_ROUNDS must be a positive integer\n'
    exit 2
fi

if [[ ! "$cpu" =~ ^[1-9][0-9]*$ ]]; then
    printf 'BENCH_CPU must be a positive integer\n'
    exit 2
fi

if [ ! -f "$repo/$source" ]; then
    printf 'Missing benchmark source: %s\n' "$source"
    exit 1
fi

if [[ -n "$factory_target$factory_before$factory_after" ]]; then
    if [[ -z "$factory_target" ||
        -z "$factory_before" ||
        -z "$factory_after" ]]; then
        printf 'All three BENCH_FACTORY variables are required\n'
        exit 2
    fi

    for fixture in "$factory_before" "$factory_after"; do
        if [ ! -f "$repo/$fixture" ]; then
            printf 'Missing factory fixture: %s\n' "$fixture"
            exit 1
        fi
    done
fi

mkdir -p "$repo/dist/benchmark"

run_dir="$(mktemp -d "$repo/dist/benchmark/compare.XXXXXXXX")"
work_dir="$(mktemp -d)"

cleanup() {
    for revision in before after; do
        tree="$work_dir/$revision"

        if [ -d "$tree" ]; then
            git -C "$repo" worktree remove --force "$tree" || true
        fi
    done

    rmdir "$work_dir" 2>/dev/null || true
    printf '\nBenchmark artifacts: %s\n' "$run_dir"
}

trap cleanup EXIT

printf '\n=== Create isolated worktrees ===\n'

git -C "$repo" worktree add --detach \
    "$work_dir/before" "$before_rev"

git -C "$repo" worktree add --detach \
    "$work_dir/after" "$after_rev"

for revision in before after; do
    cp "$repo/$source" "$work_dir/$revision/$source"
done

cmp "$work_dir/before/$source" \
    "$work_dir/after/$source"

if [ -n "$factory_target" ]; then
    cp "$repo/$factory_before" "$work_dir/before/$factory_target"
    cp "$repo/$factory_after" "$work_dir/after/$factory_target"
fi

printf '\n=== Record measurement environment ===\n'

{
    printf 'Before: %s\n' "$before_rev"
    printf 'After: %s\n' "$after_rev"
    printf 'Package: %s\n' "$package"
    printf 'Pattern: %s\n' "$pattern"
    printf 'Rounds: %s\n' "$rounds"
    printf 'Duration: %s\n' "$duration"
    printf 'CPU: %s\n' "$cpu"

    go version
    go env GOOS GOARCH GOAMD64 CGO_ENABLED GOTOOLCHAIN GOFLAGS

    if command -v lscpu >/dev/null 2>&1; then
        lscpu
    fi

    if [ -r /sys/fs/cgroup/cpu.max ]; then
        cat /sys/fs/cgroup/cpu.max
    fi

    if [ -r /sys/fs/cgroup/memory.max ]; then
        cat /sys/fs/cgroup/memory.max
    fi

    printf 'TMPDIR: %s\n' "${TMPDIR:-/tmp}"

    sha256sum "$repo/$source"

    if [ -n "$factory_target" ]; then
        printf 'Factory target: %s\n' "$factory_target"
        printf 'Before buffer: %s\n' "$buffer_before"
        printf 'After buffer: %s\n' "$buffer_after"
        printf 'Before managed: %s\n' "$managed_before"
        printf 'After managed: %s\n' "$managed_after"

        sha256sum "$repo/$factory_before" "$repo/$factory_after"
    fi
} >"$run_dir/environment.txt"

cp "$repo/$source" "$run_dir/benchmark-source.go.txt"

if [ -n "$factory_target" ]; then
    cp "$repo/$factory_before" "$run_dir/factory-before.go.txt"
    cp "$repo/$factory_after" "$run_dir/factory-after.go.txt"
fi

printf '\n=== Compile benchmark binaries ===\n'

for revision in before after; do
    (
        cd "$work_dir/$revision"

        go test -mod=readonly \
            -c \
            -o "$run_dir/$revision.test" \
            "$package"
    )
done

run_benchmark() {
    local revision="$1"
    local round="$2"
    local buffer="$buffer_before"
    local managed="$managed_before"

    if [ "$revision" = after ]; then
        buffer="$buffer_after"
        managed="$managed_after"
    fi

    printf '\n=== %s: measurement round %s ===\n' \
        "$revision" "$round"

    (
        cd "$work_dir/$revision"

        BENCH_FILE_BUFFER="$buffer" \
            BENCH_FILE_MANAGED="$managed" \
            GOMAXPROCS="$cpu" "$run_dir/$revision.test" \
            -test.run='^$' \
            -test.bench="$pattern" \
            -test.benchmem \
            -test.benchtime="$duration" \
            -test.count=1 \
            -test.cpu="$cpu"
    ) | tee "$run_dir/$revision-$round.txt"

    cat "$run_dir/$revision-$round.txt" \
        >>"$run_dir/$revision.txt"
}

for ((round = 1; round <= rounds; round++)); do
    if [ "$((round % 2))" -eq 1 ]; then
        run_benchmark before "$round"
        run_benchmark after "$round"
    else
        run_benchmark after "$round"
        run_benchmark before "$round"
    fi
done

printf '\n=== Summarize measurements ===\n'

python3 "$repo/benchmark/summarize.py" \
    "$run_dir/before.txt" \
    "$run_dir/after.txt" \
    --rounds "$rounds" |
    tee "$run_dir/summary.txt"
