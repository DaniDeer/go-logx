package logx_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"strings"
	"testing"
	"time"

	"github.com/DaniDeer/go-logx/internal/testutil"
	"github.com/DaniDeer/go-logx/logx"
)

func requireResourceQualification(t *testing.T) {
	t.Helper()

	if os.Getenv("LOGX_QUALIFY_RESOURCES") != "1" {
		t.Skip("explicit resource qualification required")
	}
}

func TestFileResourceQualification_Workers(t *testing.T) {
	requireResourceQualification(t)

	cases := []struct {
		name    string
		policy  *logx.FilePolicy
		workers int
	}{
		{
			name: "NoFile",
		},
		{
			name:   "Direct",
			policy: &logx.FilePolicy{},
		},
		{
			name: "Buffered",
			policy: &logx.FilePolicy{
				Buffer: logx.BufferPolicy{MaxBytes: 8192},
			},
		},
		{
			name: "DeliveryOnly",
			policy: &logx.FilePolicy{
				Buffer: logx.BufferPolicy{
					MaxBytes: 8192,
					MaxDelay: time.Second,
				},
			},
			workers: 1,
		},
		{
			name: "MaintenanceOnly",
			policy: &logx.FilePolicy{
				Maintenance: logx.MaintenancePolicy{
					Interval: time.Minute,
				},
			},
			workers: 1,
		},
		{
			name: "Managed",
			policy: &logx.FilePolicy{
				Buffer: logx.BufferPolicy{
					MaxBytes: 8192,
					MaxDelay: time.Second,
				},
				Maintenance: logx.MaintenancePolicy{
					Interval: time.Minute,
				},
			},
			workers: 2,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := testutil.TempDir(t)
			resourceAssertBackendWorkers(t, 0)

			for cycle := range 10 {
				var config logx.Config

				if tc.policy != nil {
					config.File = &logx.FileConfig{
						Filename: filepath.Join(
							dir,
							fmt.Sprintf("cycle-%d.log", cycle),
						),
						Policy: tc.policy,
					}
				}

				result, err := logx.New(config)
				if err != nil {
					t.Fatal(err)
				}

				t.Cleanup(func() {
					if err := result.Cleanup(); err != nil {
						t.Error(err)
					}
				})

				resourceAssertBackendWorkers(t, tc.workers)

				result.Logger.Info("resource qualification")

				if err := result.Cleanup(); err != nil {
					t.Fatal(err)
				}

				resourceAssertBackendWorkers(t, 0)

				if err := result.Cleanup(); err != nil {
					t.Fatal(err)
				}
			}

			t.Logf(
				"10 lifecycle cycles; workers=%d; residual=0",
				tc.workers,
			)
		})
	}
}

func resourceAssertBackendWorkers(t *testing.T, want int) {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)

	for {
		var profile bytes.Buffer

		if err := pprof.Lookup("goroutine").WriteTo(&profile, 2); err != nil {
			t.Fatal(err)
		}

		got := 0

		for _, stack := range strings.Split(profile.String(), "\n\n") {
			if strings.Contains(stack, "github.com/DaniDeer/go-filesink.runDeliveryTimer(") ||
				strings.Contains(stack, "github.com/DaniDeer/go-filesink.runManagedMaintenance(") {
				got++
			}
		}

		if got == want {
			return
		}

		if time.Now().After(deadline) {
			t.Fatalf("backend workers = %d; want %d", got, want)
		}

		time.Sleep(10 * time.Millisecond)
	}
}

func resourceHeapDelta(after, before uint64) string {
	if after >= before {
		return fmt.Sprintf("%d", after-before)
	}

	return fmt.Sprintf("-%d", before-after)
}

func resourceHeapBytes() uint64 {
	runtime.GC()

	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)

	return stats.HeapAlloc
}

func TestFileResourceQualification_Footprint(t *testing.T) {
	requireResourceQualification(t)

	for _, capacity := range []int{8192, 32768, 65536} {
		for _, count := range []int{1, 8, 32} {
			name := fmt.Sprintf(
				"Buffer%dKiB/Instances%d",
				capacity/1024,
				count,
			)

			t.Run(name, func(t *testing.T) {
				qualifyResourceFootprint(t, capacity, count)
			})
		}
	}
}

func qualifyResourceFootprint(
	t *testing.T,
	capacity int,
	count int,
) {
	t.Helper()

	dir := testutil.TempDir(t)
	payload := strings.Repeat("x", 4096)

	policy := logx.DefaultFilePolicy()
	policy.Buffer.MaxBytes = capacity

	results := make([]*logx.Result, 0, count)

	defer func() {
		for _, result := range results {
			if err := result.Cleanup(); err != nil {
				t.Error(err)
			}
		}
	}()

	resourceAssertBackendWorkers(t, 0)
	baselineHeap := resourceHeapBytes()

	for i := range count {
		result, err := logx.New(logx.Config{
			File: &logx.FileConfig{
				Filename: filepath.Join(
					dir,
					fmt.Sprintf("instance-%d.log", i),
				),
				Policy: &policy,
			},
		})
		if err != nil {
			t.Fatal(err)
		}

		results = append(results, result)
	}

	resourceAssertBackendWorkers(t, 2*count)

	idleHeap := resourceHeapBytes()

	for _, result := range results {
		for range 128 {
			result.Logger.Info("resource record", "payload", payload)
		}
	}

	loadedHeap := resourceHeapBytes()

	for _, result := range results {
		if err := result.Cleanup(); err != nil {
			t.Fatal(err)
		}

		maintenanceNoFailures(t, result)
	}

	resourceAssertBackendWorkers(t, 0)

	closedHeap := resourceHeapBytes()

	// Retain the public results until after the closed-state measurement.
	runtime.KeepAlive(results)

	t.Logf(
		"instances=%d buffer=%d workers=%d residual_workers=0",
		count,
		capacity,
		2*count,
	)

	t.Logf(
		"heap_bytes baseline=%d idle=%d loaded=%d closed=%d",
		baselineHeap,
		idleHeap,
		loadedHeap,
		closedHeap,
	)

	t.Logf(
		"heap_delta idle=%s loaded=%s closed=%s released=%s",
		resourceHeapDelta(idleHeap, baselineHeap),
		resourceHeapDelta(loadedHeap, baselineHeap),
		resourceHeapDelta(closedHeap, baselineHeap),
		resourceHeapDelta(loadedHeap, closedHeap),
	)
}
