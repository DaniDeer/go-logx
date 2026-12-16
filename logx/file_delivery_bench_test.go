package logx_test

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// deliveryBenchmarkMaxIterations preserves a rotation-free workload
// for both the legacy and current default rotation thresholds.
const deliveryBenchmarkMaxIterations = 10000

func BenchmarkFileDelivery(b *testing.B) {
	validateDeliveryBenchmarkWorkload(b)

	for _, size := range []int{128, 1024, 4096} {
		b.Run(fmt.Sprintf("Payload%d", size), func(b *testing.B) {
			b.StopTimer()

			dir, err := filepath.EvalSymlinks(b.TempDir())
			if err != nil {
				b.Fatalf("resolve temporary directory: %v", err)
			}
			payload := strings.Repeat("x", size)

			b.ReportAllocs()
			b.ResetTimer()
			b.StartTimer()

			logger, cleanup, err := openDeliveryBenchmark(
				filepath.Join(dir, "application.log"),
			)
			if err != nil {
				b.Fatal(err)
			}

			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					logger.Info("delivery benchmark", "payload", payload)
				}
			})

			// Include final buffered delivery and resource release.
			err = cleanup()

			b.StopTimer()

			if err != nil {
				b.Fatal(err)
			}

			verifyDeliveryBenchmark(b, dir, payload)
		})
	}
}

// validateDeliveryBenchmarkWorkload rejects unsupported workloads
// before measurement. Fixed iterations also preserve equivalent record
// counts across backends with different delivery performance.
func validateDeliveryBenchmarkWorkload(b *testing.B) {
	b.Helper()

	setting := flag.Lookup("test.benchtime")
	if setting == nil {
		b.Fatal("file delivery benchmark requires an explicit fixed benchtime")
	}

	iterations, fixed := strings.CutSuffix(setting.Value.String(), "x")
	if !fixed {
		b.Fatalf(
			"file delivery benchmark requires -benchtime=Nx with N between 1 and %d",
			deliveryBenchmarkMaxIterations,
		)
	}

	count, err := strconv.Atoi(iterations)
	if err != nil || count < 1 || count > deliveryBenchmarkMaxIterations {
		b.Fatalf(
			"file delivery benchmark requires -benchtime=Nx with N between 1 and %d",
			deliveryBenchmarkMaxIterations,
		)
	}
}

func verifyDeliveryBenchmark(
	b *testing.B,
	dir string,
	payload string,
) {
	b.Helper()

	root, err := os.OpenRoot(dir)
	if err != nil {
		b.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			b.Error(err)
		}
	}()

	file, err := root.Open("application.log")
	if err != nil {
		b.Fatal(err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			b.Error(err)
		}
	}()

	scanner := bufio.NewScanner(file)
	count := 0

	for scanner.Scan() {
		var record struct {
			Message string `json:"msg"`
			Payload string `json:"payload"`
		}

		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			b.Fatal(err)
		}

		if record.Message != "delivery benchmark" ||
			record.Payload != payload {
			b.Fatal("unexpected benchmark record")
		}

		count++
	}

	if err := scanner.Err(); err != nil {
		b.Fatal(err)
	}

	if count != b.N {
		b.Fatalf("delivered records = %d; want %d", count, b.N)
	}
}
