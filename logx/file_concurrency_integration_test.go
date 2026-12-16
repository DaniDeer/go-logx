package logx_test

import (
	"bytes"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/DaniDeer/go-logx/internal/testutil"
	"github.com/DaniDeer/go-logx/logx"
)

func TestFileConcurrencyIntegration_RecordIntegrity(t *testing.T) {
	const workers = 8
	const records = 64
	result, root := maintenanceLogger(t, logx.FilePolicy{
		Rotation: logx.RotationPolicy{MaxBytes: 16 * 1024},
		Buffer:   logx.BufferPolicy{MaxBytes: 8192},
	})
	var group sync.WaitGroup
	start := make(chan struct{})
	for worker := range workers {
		group.Add(1)
		go func() {
			defer group.Done()
			<-start
			logger := result.Logger.With("worker", worker)
			for sequence := range records {
				logger.Info("concurrent record", "sequence", sequence, "payload", strings.Repeat("x", 100+sequence))
			}
		}()
	}
	for _, operation := range []struct {
		name string
		call func() error
	}{
		{"Flush", result.File.Flush}, {"Sync", result.File.Sync},
		{"Rotate", result.File.Rotate}, {"Maintain", result.File.Maintain},
	} {
		group.Add(1)
		go func() {
			defer group.Done()
			<-start
			for range 16 {
				if err := operation.call(); err != nil {
					t.Errorf("%s: %v", operation.name, err)
					return
				}
			}
		}()
	}
	group.Add(1)
	go func() {
		defer group.Done()
		<-start
		for range 128 {
			maintenanceNoFailures(t, result)
		}
	}()
	close(start)
	group.Wait()
	// All producers and controls have joined before final reporting.
	for range 8 {
		group.Add(1)
		go func() {
			defer group.Done()
			if err := result.Cleanup(); err != nil {
				t.Error(err)
			}
		}()
	}
	group.Wait()
	maintenanceNoFailures(t, result)
	var paths []string
	for _, segment := range maintenanceSegments(t, root) {
		paths = append(paths, filepath.Join(segment, "raw"))
	}
	if len(paths) == 0 {
		t.Fatal("expected completed archives")
	}
	paths = append(paths, maintenanceFilename)
	var next [workers]int
	for _, path := range paths {
		data := maintenanceRead(t, root, path)
		if len(data) == 0 && path == maintenanceFilename {
			continue
		}
		if len(data) == 0 || !bytes.HasSuffix(data, []byte("\n")) {
			t.Fatalf("invalid segment: %s", path)
		}
		for _, record := range decodeIntegrationRecords(t, data) {
			worker, ok := record["worker"].(float64)
			if !ok || worker < 0 || worker >= workers || worker != float64(int(worker)) {
				t.Fatalf("invalid worker: %v", record)
			}
			id := int(worker)
			if next[id] >= records {
				t.Fatalf("extra record for worker %d", id)
			}
			assertIntegrationValue(t, record, "msg", "concurrent record")
			assertIntegrationValue(t, record, "sequence", float64(next[id]))
			assertIntegrationValue(t, record, "payload", strings.Repeat("x", 100+next[id]))
			next[id]++
		}
	}
	for worker, count := range next {
		if count != records {
			t.Errorf("worker %d: %d records; want %d", worker, count, records)
		}
	}
}

func TestFileConcurrencyIntegration_TimedDelivery(t *testing.T) {
	result, root := maintenanceLogger(t, logx.FilePolicy{Buffer: logx.BufferPolicy{MaxBytes: 8192, MaxDelay: 20 * time.Millisecond}})
	result.Logger.Info("timed record")
	deadline := time.NewTimer(5 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		data := maintenanceRead(t, root, maintenanceFilename)
		// Reads may overlap the worker's write; wait for a complete record.
		if bytes.HasSuffix(data, []byte("\n")) {
			records := decodeIntegrationRecords(t, data)
			if len(records) != 1 {
				t.Fatalf("record count = %d; want 1", len(records))
			}
			assertIntegrationValue(t, records[0], "msg", "timed record")
			break
		}
		select {
		case <-deadline.C:
			t.Fatal("timed delivery not observed within test timeout")
		case <-ticker.C:
		}
	}
	if err := result.Cleanup(); err != nil {
		t.Fatal(err)
	}
	maintenanceNoFailures(t, result)
	records := decodeIntegrationRecords(t, maintenanceRead(t, root, maintenanceFilename))
	if len(records) != 1 {
		t.Fatalf("final record count = %d; want 1", len(records))
	}
	assertIntegrationValue(t, records[0], "msg", "timed record")
}

func TestFileConcurrencyIntegration_CleanupAndControls(t *testing.T) {
	result, root := maintenanceLogger(t, logx.FilePolicy{Buffer: logx.BufferPolicy{MaxBytes: 8192}})
	// Establish a record before racing control operations against cleanup.
	result.Logger.Info("before cleanup")
	var group sync.WaitGroup
	start := make(chan struct{})
	for _, operation := range []struct {
		name string
		call func() error
	}{
		{"Flush", result.File.Flush}, {"Sync", result.File.Sync},
		{"Rotate", result.File.Rotate}, {"Maintain", result.File.Maintain},
	} {
		group.Add(1)
		go func() {
			defer group.Done()
			<-start
			for range 16 {
				if err := operation.call(); err != nil && !errors.Is(err, fs.ErrClosed) {
					t.Errorf("%s: %v", operation.name, err)
					return
				}
			}
		}()
	}
	for range 8 {
		group.Add(1)
		go func() {
			defer group.Done()
			<-start
			if err := result.Cleanup(); err != nil {
				t.Error(err)
			}
		}()
	}
	close(start)
	group.Wait()
	maintenanceNoFailures(t, result)
	var paths []string

	// Cleanup may win before rotation creates the archive namespace.
	if _, err := root.Stat(maintenanceArchiveDir); err == nil {
		for _, segment := range maintenanceSegments(t, root) {
			paths = append(paths, filepath.Join(segment, "raw"))
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}

	paths = append(paths, maintenanceFilename)
	count := 0
	for _, path := range paths {
		data := maintenanceRead(t, root, path)
		if len(data) == 0 && path == maintenanceFilename {
			continue
		}
		for _, record := range decodeIntegrationRecords(t, data) {
			assertIntegrationValue(t, record, "msg", "before cleanup")
			count++
		}
	}
	if count != 1 {
		t.Fatalf("record count = %d; want 1", count)
	}
	// Late handler errors are observable but cannot change completed cleanup.
	record := slog.NewRecord(time.Now(), slog.LevelInfo, "late record", 0)
	if err := result.Logger.Handler().Handle(t.Context(), record); !errors.Is(err, fs.ErrClosed) {
		t.Errorf("late delivery = %v; want fs.ErrClosed", err)
	}
	got := result.Diagnostics.Snapshot()
	if got.File.Delivery.Count != 1 || !errors.Is(got.File.Delivery.First, fs.ErrClosed) || !errors.Is(got.File.Delivery.Last, fs.ErrClosed) {
		t.Errorf("unexpected late delivery history: %+v", got.File.Delivery)
	}
	if got.Console.Delivery.Count != 0 || got.File.BufferedDelivery.Count != 0 || got.File.Maintenance.Count != 0 {
		t.Errorf("late delivery affected another domain: %+v", got)
	}
	if err := result.Cleanup(); err != nil {
		t.Errorf("late observation changed cached cleanup: %v", err)
	}
}

func TestFileConcurrencyIntegration_ActiveLoggingDuringCleanup(t *testing.T) {
	const (
		workers = 8
		records = 128
		closers = 8
	)

	dir := testutil.TempDir(t)
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	})

	result, err := logx.New(logx.Config{
		File: &logx.FileConfig{
			Filename: filepath.Join(dir, maintenanceFilename),
			Policy: &logx.FilePolicy{
				Buffer: logx.BufferPolicy{MaxBytes: 8192},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := result.Cleanup(); err != nil &&
			!errors.Is(err, fs.ErrClosed) {
			t.Error(err)
		}
	})

	var accepted [workers][records]bool
	var rejected [workers]int

	var group sync.WaitGroup

	ready := make(chan struct{}, workers)
	start := make(chan struct{})
	cleanupResults := make(chan error, closers)

	for worker := range workers {
		group.Add(1)
		go func() {
			defer group.Done()

			logger := result.Logger.With("worker", worker)

			deliver := func(sequence int) {
				record := slog.NewRecord(
					time.Now(),
					slog.LevelInfo,
					"cleanup race record",
					0,
				)
				record.AddAttrs(
					slog.Int("sequence", sequence),
					slog.String("payload", strings.Repeat("x", 100+sequence)),
				)

				err := logger.Handler().Handle(t.Context(), record)
				switch {
				case err == nil:
					accepted[worker][sequence] = true
				case errors.Is(err, fs.ErrClosed):
					rejected[worker]++
				default:
					t.Errorf("unexpected delivery error: %v", err)
				}
			}

			// Establish accepted records from every worker.
			deliver(0)
			ready <- struct{}{}
			<-start

			for sequence := 1; sequence < records; sequence++ {
				deliver(sequence)
			}
		}()
	}

	for range workers {
		<-ready
	}

	for range closers {
		group.Add(1)
		go func() {
			defer group.Done()
			<-start
			cleanupResults <- result.Cleanup()
		}()
	}

	// Release producers and cleanup callers concurrently.
	close(start)
	group.Wait()

	var completed error
	for i := range closers {
		err := <-cleanupResults

		if err != nil && !errors.Is(err, fs.ErrClosed) {
			t.Errorf("unexpected cleanup error: %v", err)
		}

		if i == 0 {
			completed = err
		} else if !errors.Is(err, completed) {
			t.Errorf("cleanup caller %d received a different result", i)
		}
	}

	var acceptedCount, rejectedCount int
	for worker := range workers {
		if !accepted[worker][0] {
			t.Errorf("worker %d lost initial delivery", worker)
		}
		for _, ok := range accepted[worker] {
			if ok {
				acceptedCount++
			}
		}
		rejectedCount += rejected[worker]
	}

	if acceptedCount+rejectedCount != workers*records {
		t.Fatal("delivery accounting mismatch")
	}

	data := maintenanceRead(t, root, maintenanceFilename)
	if !bytes.HasSuffix(data, []byte("\n")) {
		t.Fatal("missing final record delimiter")
	}

	decoded := decodeIntegrationRecords(t, data)
	if len(decoded) != acceptedCount {
		t.Fatalf("persisted records = %d; accepted = %d",
			len(decoded), acceptedCount)
	}

	var seen [workers][records]bool
	var next [workers]int

	for _, record := range decoded {
		worker, workerOK := record["worker"].(float64)
		sequence, sequenceOK := record["sequence"].(float64)

		if !workerOK || !sequenceOK ||
			worker < 0 || worker >= workers ||
			sequence < 0 || sequence >= records ||
			worker != float64(int(worker)) ||
			sequence != float64(int(sequence)) {
			t.Fatalf("invalid record identity: %v", record)
		}

		w, s := int(worker), int(sequence)

		if !accepted[w][s] || seen[w][s] {
			t.Fatalf("unexpected or duplicate record: %d/%d", w, s)
		}

		if s < next[w] {
			t.Fatalf("record order regressed: %d/%d", w, s)
		}

		seen[w][s] = true
		next[w] = s + 1

		assertIntegrationValue(t, record, "msg", "cleanup race record")
		assertIntegrationValue(t, record, "payload", strings.Repeat("x", 100+s))
	}

	if seen != accepted {
		t.Fatal("persisted records differ from accepted records")
	}

	got := result.Diagnostics.Snapshot()

	if got.File.Delivery.Count != uint64(rejectedCount) {
		t.Errorf("delivery failures = %d; rejected = %d",
			got.File.Delivery.Count, rejectedCount)
	}

	if rejectedCount > 0 &&
		(!errors.Is(got.File.Delivery.First, fs.ErrClosed) ||
			!errors.Is(got.File.Delivery.Last, fs.ErrClosed)) {
		t.Errorf("unexpected delivery history: %+v", got.File.Delivery)
	}

	if got.Console.Delivery != (logx.FailureHistory{}) ||
		got.File.BufferedDelivery != (logx.FailureHistory{}) ||
		got.File.Maintenance != (logx.FailureHistory{}) {
		t.Errorf("failure crossed diagnostic domains: %+v", got)
	}

	// A guaranteed late attempt must update live diagnostics
	// without changing the completed cleanup result.
	late := slog.NewRecord(time.Now(), slog.LevelInfo, "late record", 0)
	if err := result.Logger.Handler().Handle(t.Context(), late); !errors.Is(err, fs.ErrClosed) {
		t.Errorf("late delivery = %v; want fs.ErrClosed", err)
	}

	if count := result.Diagnostics.Snapshot().File.Delivery.Count; count != uint64(rejectedCount+1) {
		t.Errorf("late delivery count = %d; want %d", count, rejectedCount+1)
	}

	if err := result.Cleanup(); !errors.Is(err, completed) {
		t.Errorf("completed cleanup changed: %v", err)
	}

	t.Logf("accepted=%d rejected=%d persisted=%d",
		acceptedCount, rejectedCount, len(decoded))
}
