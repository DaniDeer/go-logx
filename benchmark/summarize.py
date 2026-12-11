#!/usr/bin/env python3
"""Compare reproducible Go benchmark measurements."""

import argparse
import re
from collections import defaultdict
from pathlib import Path
from statistics import median


PATTERN = re.compile(
    r"^(Benchmark\S+)\s+"
    r"\d+\s+"
    r"([\d.]+)\s+ns/op\s+"
    r"([\d.]+)\s+B/op\s+"
    r"([\d.]+)\s+allocs/op"
)


def read_measurements(path):
    results = defaultdict(list)

    for line in path.read_text().splitlines():
        match = PATTERN.match(line)

        if match:
            name, *values = match.groups()
            results[name].append(tuple(map(float, values)))

    if not results:
        raise ValueError(f"No benchmark measurements in {path}")

    return results


def change(before, after):
    if before == 0:
        return "0.0%" if after == 0 else "n/a"

    return f"{(after / before - 1) * 100:+.1f}%"


def format_value(value):
    return f"{value:.2f}".rstrip("0").rstrip(".")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("before", type=Path)
    parser.add_argument("after", type=Path)
    parser.add_argument("--rounds", type=int, default=5)
    args = parser.parse_args()

    before = read_measurements(args.before)
    after = read_measurements(args.after)

    if before.keys() != after.keys():
        raise SystemExit("Benchmark scenario sets differ")

    for name in before:
        if len(before[name]) != args.rounds:
            raise SystemExit(f"Unexpected before count: {name}")

        if len(after[name]) != args.rounds:
            raise SystemExit(f"Unexpected after count: {name}")

    print(f"Scenarios: {len(before)}")
    print(f"Repetitions per revision: {args.rounds}")
    print(f"Total measurements: {len(before) * args.rounds * 2}")

    for index, metric in enumerate(
        ("ns/op", "B/op", "allocs/op")
    ):
        print(f"\n=== Median {metric} ===")
        print(
            f"{'Scenario':<56} "
            f"{'Before':>12} "
            f"{'After':>12} "
            f"{'Change':>10}"
        )

        for name in before:
            previous = median(
                row[index] for row in before[name]
            )
            current = median(
                row[index] for row in after[name]
            )

            print(
                f"{name:<56} "
                f"{format_value(previous):>12} "
                f"{format_value(current):>12} "
                f"{change(previous, current):>10}"
            )

    print("\n=== Execution time ranges (ns/op) ===")

    for name in before:
        previous = [row[0] for row in before[name]]
        current = [row[0] for row in after[name]]

        overlap = (
            max(min(previous), min(current))
            <= min(max(previous), max(current))
        )

        print(
            f"{name:<56} "
            f"before={min(previous):g}..{max(previous):g} "
            f"after={min(current):g}..{max(current):g} "
            f"overlap={'yes' if overlap else 'no'}"
        )


if __name__ == "__main__":
    main()
