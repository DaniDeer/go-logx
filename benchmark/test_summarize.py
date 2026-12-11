"""Tests for the benchmark measurement summary."""

import io
import sys
import tempfile
import unittest
from contextlib import redirect_stdout
from pathlib import Path
from unittest.mock import patch

from summarize import change, main, read_measurements


def measurement(name, time, allocated=128, allocations=2):
    return (
        f"{name} 1000 {time} ns/op "
        f"{allocated} B/op {allocations} allocs/op\n"
    )


class BenchmarkSummaryTests(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.root = Path(directory.name)

    def write(self, name, content):
        path = self.root / name
        path.write_text(content, encoding="utf-8")
        return path

    def summarize(self, before, after, rounds):
        output = io.StringIO()

        arguments = [
            "summarize.py",
            str(before),
            str(after),
            "--rounds",
            str(rounds),
        ]

        with patch.object(sys, "argv", arguments):
            with redirect_stdout(output):
                main()

        return output.getvalue()

    def test_parse_measurements(self):
        path = self.write(
            "before.txt",
            "goos: linux\n"
            "goarch: amd64\n"
            + measurement("BenchmarkExample", 100.5)
            + measurement("BenchmarkExample", 120.5)
            + "PASS\n",
        )

        results = read_measurements(path)

        self.assertEqual(
            results["BenchmarkExample"],
            [(100.5, 128.0, 2.0), (120.5, 128.0, 2.0)],
        )

    def test_relative_changes(self):
        self.assertEqual(change(100, 80), "-20.0%")
        self.assertEqual(change(100, 120), "+20.0%")
        self.assertEqual(change(100, 100), "+0.0%")

    def test_zero_baseline(self):
        self.assertEqual(change(0, 0), "0.0%")
        self.assertEqual(change(0, 100), "n/a")

    def test_missing_measurements(self):
        path = self.write("empty.txt", "PASS\n")

        with self.assertRaisesRegex(ValueError, "No benchmark"):
            read_measurements(path)

    def test_median_summary(self):
        before = self.write(
            "before.txt",
            "".join(
                measurement("BenchmarkExample", value)
                for value in (100, 900, 110)
            ),
        )

        after = self.write(
            "after.txt",
            "".join(
                measurement("BenchmarkExample", value)
                for value in (80, 90, 800)
            ),
        )

        output = self.summarize(before, after, 3)

        self.assertIn("Total measurements: 6", output)
        self.assertIn("-18.2%", output)
        self.assertIn("before=100..900", output)
        self.assertIn("after=80..800", output)
        self.assertIn("overlap=yes", output)

    def test_scenario_mismatch(self):
        before = self.write(
            "before.txt",
            measurement("BenchmarkBefore", 100),
        )

        after = self.write(
            "after.txt",
            measurement("BenchmarkAfter", 100),
        )

        with self.assertRaisesRegex(SystemExit, "scenario sets differ"):
            self.summarize(before, after, 1)

    def test_repetition_mismatch(self):
        before = self.write(
            "before.txt",
            measurement("BenchmarkExample", 100),
        )

        after = self.write(
            "after.txt",
            measurement("BenchmarkExample", 90)
            + measurement("BenchmarkExample", 95),
        )

        with self.assertRaisesRegex(SystemExit, "Unexpected after count"):
            self.summarize(before, after, 1)


if __name__ == "__main__":
    unittest.main()
