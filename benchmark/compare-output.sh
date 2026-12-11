#!/usr/bin/env bash

set -euo pipefail

if [ "$#" -lt 2 ] || [ "$#" -gt 3 ]; then
    printf 'Usage: %s <before> <after> [scenario]\n' "$0"
    exit 2
fi

repo="$(git rev-parse --show-toplevel)"
before_rev="$(git -C "$repo" rev-parse --verify "$1^{commit}")"
after_rev="$(git -C "$repo" rev-parse --verify "$2^{commit}")"
scenario="${3:-Multi/Nested}"

mkdir -p "$repo/dist/benchmark"

run_dir="$(mktemp -d "$repo/dist/benchmark/output.XXXXXXXX")"
work_dir="$(mktemp -d)"

cleanup() {
    for revision in before after; do
        tree="$work_dir/$revision"

        if [ -d "$tree" ]; then
            git -C "$repo" worktree remove --force "$tree" || true
        fi
    done

    rmdir "$work_dir" 2>/dev/null || true
    printf '\nOutput artifacts: %s\n' "$run_dir"
}

trap cleanup EXIT

git -C "$repo" worktree add --detach \
    "$work_dir/before" "$before_rev"

git -C "$repo" worktree add --detach \
    "$work_dir/after" "$after_rev"

cat >"$run_dir/probe.go.txt" <<'EOF'
package errx_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"os"
	"testing"
)

func TestBenchmarkOutputProbe(t *testing.T) {
	name := os.Getenv("GLX_SCENARIO")

	for _, scenario := range errorBenchmarkScenarios() {
		if scenario.name != name {
			continue
		}

		var output bytes.Buffer

		logger := slog.New(
			slog.NewJSONHandler(&output, nil),
		)

		logger.Error(
			"operation failed",
			slog.Any("error", scenario.build()),
		)

		if !json.Valid(output.Bytes()) {
			t.Fatal("invalid JSON output")
		}

		path := os.Getenv("GLX_OUTPUT_FILE")

		if err := os.WriteFile(path, output.Bytes(), 0600); err != nil {
			t.Fatalf("write output: %v", err)
		}

		return
	}

	t.Fatalf("unknown benchmark scenario: %s", name)
}
EOF

for revision in before after; do
    tree="$work_dir/$revision"

    cp "$repo/errx/render_bench_test.go" \
        "$tree/errx/render_bench_test.go"

    cp "$run_dir/probe.go.txt" \
        "$tree/errx/render_output_probe_test.go"

    (
        cd "$tree"

        GLX_SCENARIO="$scenario" \
            GLX_OUTPUT_FILE="$run_dir/$revision.json" \
            go test -mod=readonly -count=1 \
            -run '^TestBenchmarkOutputProbe$' \
            ./errx/
    )
done

python3 - "$run_dir" <<'PY' | tee "$run_dir/summary.txt"
import json
import sys
from collections import Counter
from pathlib import Path

root = Path(sys.argv[1])


def inspect(value):
    counts = Counter()

    def walk(node, depth=0):
        counts["max_depth"] = max(counts["max_depth"], depth)

        if isinstance(node, dict):
            counts["objects"] += 1
            counts["object_keys"] += len(node)

            for key, child in node.items():
                if key == "message":
                    counts["message_fields"] += 1
                elif key == "cause":
                    counts["cause_fields"] += 1
                elif key == "stack_trace":
                    counts["stack_traces"] += 1
                    if isinstance(child, list):
                        counts["stack_frames"] += len(child)
                elif key == "_errx":
                    counts["diagnostic_groups"] += 1

                if key.isdecimal():
                    counts["indexed_branches"] += 1

                walk(child, depth + 1)

        elif isinstance(node, list):
            counts["arrays"] += 1
            for child in node:
                walk(child, depth + 1)

        else:
            counts["scalar_values"] += 1

    walk(value)
    return counts


results = {}

for revision in ("before", "after"):
    raw = (root / f"{revision}.json").read_bytes()
    record = json.loads(raw)
    error = record["error"]

    metrics = inspect(error)
    metrics["record_bytes"] = len(raw)
    metrics["compact_error_bytes"] = len(
        json.dumps(
            error,
            separators=(",", ":"),
            ensure_ascii=False,
        ).encode("utf-8")
    )

    results[revision] = metrics

    (root / f"{revision}.pretty.json").write_text(
        json.dumps(record, indent=2, ensure_ascii=False) + "\n"
    )

print(f"{'Metric':<25} {'Before':>12} {'After':>12} {'Ratio':>10}")

for key in sorted(set(results["before"]) | set(results["after"])):
    before = results["before"][key]
    after = results["after"][key]
    ratio = f"{after / before:.2f}x" if before else "n/a"

    print(f"{key:<25} {before:>12} {after:>12} {ratio:>10}")
PY
