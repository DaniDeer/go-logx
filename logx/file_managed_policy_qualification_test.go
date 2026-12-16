package logx_test

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/DaniDeer/go-logx/logx"
)

func TestFileManagedPolicyQualification(t *testing.T) {
	if os.Getenv("LOGX_QUALIFY_PRODUCTION_TIMERS") != "1" {
		t.Skip("explicit production timer qualification required")
	}

	cases := []struct {
		name     string
		capacity int
	}{
		{name: "Default"},
		{name: "Buffer8KiB", capacity: 8192},
		{name: "Buffer32KiB", capacity: 32768},
		{name: "Buffer64KiB", capacity: 65536},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			policy := logx.DefaultFilePolicy()

			var configuredPolicy *logx.FilePolicy

			if tc.capacity != 0 {
				policy.Buffer.MaxBytes = tc.capacity
				configuredPolicy = &policy
			}

			result, root := maintenanceLoggerWithPolicy(t, configuredPolicy)

			// Prepare an archive for scheduled maintenance.
			maintenanceRotate(t, result, 1)

			segments := maintenanceSegments(t, root)
			if len(segments) != 1 {
				t.Fatalf("archives = %d; want 1", len(segments))
			}

			segment := segments[0]
			raw := maintenanceRead(t, root, filepath.Join(segment, "raw"))

			// A single record fits into every candidate buffer.
			// Do not explicitly flush, synchronize or rotate it.
			started := time.Now()
			result.Logger.Info("timed record")

			// Delivery may already have completed when this goroutine
			// resumes. Verify the record without assuming that the
			// first observation precedes the delivery timer.
			deliveryDeadline := started.Add(policy.Buffer.MaxDelay + 5*time.Second)

			for {
				data := maintenanceRead(t, root, maintenanceFilename)

				if bytes.HasSuffix(data, []byte("\n")) {
					records := decodeIntegrationRecords(t, data)
					if len(records) != 1 {
						t.Fatalf("records = %d; want 1", len(records))
					}

					assertIntegrationValue(t, records[0], "msg", "timed record")
					break
				}

				if time.Now().After(deliveryDeadline) {
					t.Fatal("production timed delivery not observed")
				}

				time.Sleep(20 * time.Millisecond)
			}

			t.Logf("timed delivery observed after %s", time.Since(started))

			// Only the managed worker may compress the archive.
			maintenanceDeadline := started.Add(
				policy.Maintenance.Interval + 15*time.Second,
			)

			for {
				_, err := root.Stat(filepath.Join(segment, "raw.gz"))
				if err == nil {
					break
				}

				if !errors.Is(err, fs.ErrNotExist) {
					t.Fatal(err)
				}

				if time.Now().After(maintenanceDeadline) {
					t.Fatal("production scheduled maintenance not observed")
				}

				time.Sleep(100 * time.Millisecond)
			}

			t.Logf("scheduled compression observed after %s", time.Since(started))

			// Join both managed workers before final verification.
			if err := result.Cleanup(); err != nil {
				t.Fatal(err)
			}

			maintenanceAssertCompressed(t, root, segment, raw)
			maintenanceNoFailures(t, result)

			records := decodeIntegrationRecords(
				t,
				maintenanceRead(t, root, maintenanceFilename),
			)

			if len(records) != 1 {
				t.Fatalf("final records = %d; want 1", len(records))
			}

			assertIntegrationValue(t, records[0], "msg", "timed record")

			if err := result.Cleanup(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
