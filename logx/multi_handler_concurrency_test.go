package logx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"testing"
)

func TestMultiHandler_ConcurrentLogging(t *testing.T) {
	const (
		workers          = 16
		recordsPerWorker = 64
		expectedRecords  = workers * recordsPerWorker * 2
	)

	var outputs [2]bytes.Buffer

	handler := NewMultiHandler(
		slog.NewJSONHandler(&outputs[0], nil),
		slog.NewJSONHandler(&outputs[1], nil),
	)

	parent := slog.New(handler).With(
		"service", "concurrency-test",
	)

	var wg sync.WaitGroup

	start := make(chan struct{})

	for worker := 0; worker < workers; worker++ {
		wg.Add(1)

		go func(worker int) {
			defer wg.Done()

			<-start

			for sequence := 0; sequence < recordsPerWorker; sequence++ {
				parent.Info(
					"parent event",
					"worker", worker,
					"sequence", sequence,
				)

				derived := parent.
					WithGroup("worker_context").
					With("id", worker)

				derived.Info(
					"derived event",
					"sequence", sequence,
				)
			}
		}(worker)
	}

	close(start)
	wg.Wait()

	for sink, output := range outputs {
		t.Run(fmt.Sprintf("sink_%d", sink), func(t *testing.T) {
			lines := bytes.Split(
				bytes.TrimSpace(output.Bytes()),
				[]byte("\n"),
			)

			if len(lines) != expectedRecords {
				t.Fatalf(
					"record count = %d; want %d",
					len(lines),
					expectedRecords,
				)
			}

			type recordID struct {
				worker   int
				sequence int
				derived  bool
			}

			seen := make(map[recordID]struct{}, expectedRecords)

			for _, line := range lines {
				var record struct {
					Message  string `json:"msg"`
					Service  string `json:"service"`
					Worker   *int   `json:"worker"`
					Sequence *int   `json:"sequence"`

					WorkerContext *struct {
						ID       *int `json:"id"`
						Sequence *int `json:"sequence"`
					} `json:"worker_context"`
				}

				if err := json.Unmarshal(line, &record); err != nil {
					t.Fatalf("decode record: %v", err)
				}

				if record.Service != "concurrency-test" {
					t.Fatalf(
						"unexpected service: %q",
						record.Service,
					)
				}

				var id recordID

				switch record.Message {
				case "parent event":
					if record.WorkerContext != nil {
						t.Fatal("derived attributes leaked into parent")
					}

					if record.Worker == nil || record.Sequence == nil {
						t.Fatal("missing parent record attributes")
					}

					id = recordID{
						worker:   *record.Worker,
						sequence: *record.Sequence,
					}

				case "derived event":
					if record.Worker != nil || record.Sequence != nil {
						t.Fatal("derived attributes escaped their group")
					}

					if record.WorkerContext == nil ||
						record.WorkerContext.ID == nil ||
						record.WorkerContext.Sequence == nil {
						t.Fatal("missing derived record attributes")
					}

					id = recordID{
						worker:   *record.WorkerContext.ID,
						sequence: *record.WorkerContext.Sequence,
						derived:  true,
					}

				default:
					t.Fatalf(
						"unexpected message: %q",
						record.Message,
					)
				}

				if id.worker < 0 || id.worker >= workers {
					t.Fatalf("invalid worker: %d", id.worker)
				}

				if id.sequence < 0 ||
					id.sequence >= recordsPerWorker {
					t.Fatalf("invalid sequence: %d", id.sequence)
				}

				if _, exists := seen[id]; exists {
					t.Fatalf("duplicate record: %+v", id)
				}

				seen[id] = struct{}{}
			}

			if len(seen) != expectedRecords {
				t.Errorf(
					"unique records = %d; want %d",
					len(seen),
					expectedRecords,
				)
			}
		})
	}
}
