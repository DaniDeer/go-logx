package observation

import (
	"errors"
	"math"
	"sync"
	"testing"
)

func TestState_ZeroValue(t *testing.T) {
	var state State

	got := state.Snapshot()

	if got.Count != 0 || got.First != nil || got.Last != nil {
		t.Errorf("unexpected zero-value snapshot: %+v", got)
	}
}

func TestState_IgnoreNilError(t *testing.T) {
	var state State

	state.Record(nil)

	got := state.Snapshot()

	if got.Count != 0 || got.First != nil || got.Last != nil {
		t.Errorf("nil error changed empty state: %+v", got)
	}

	fault := errors.New("delivery failed")

	state.Record(fault)

	for range 10 {
		state.Record(nil)
	}

	got = state.Snapshot()

	if got.Count != 1 ||
		!errors.Is(got.First, fault) ||
		!errors.Is(got.Last, fault) {
		t.Errorf("nil error changed populated state: %+v", got)
	}
}

func TestState_FirstAndLastError(t *testing.T) {
	var state State

	first := errors.New("first failure")
	second := errors.New("second failure")
	third := errors.New("third failure")

	state.Record(first)

	got := state.Snapshot()

	if got.Count != 1 ||
		!errors.Is(got.First, first) ||
		!errors.Is(got.Last, first) {
		t.Errorf("unexpected first observation: %+v", got)
	}

	state.Record(second)
	state.Record(third)

	got = state.Snapshot()

	if got.Count != 3 ||
		!errors.Is(got.First, first) ||
		!errors.Is(got.Last, third) {
		t.Errorf("unexpected final observation: %+v", got)
	}

	if errors.Is(got.Last, second) {
		t.Error("last error retains superseded failure")
	}
}

func TestState_RepeatedError(t *testing.T) {
	var state State

	fault := errors.New("repeated failure")

	const observations = 10000

	for range observations {
		state.Record(fault)
	}

	got := state.Snapshot()

	if got.Count != observations ||
		!errors.Is(got.First, fault) ||
		!errors.Is(got.Last, fault) {
		t.Errorf("unexpected repeated-error state: %+v", got)
	}
}

func TestState_CounterSaturation(t *testing.T) {
	first := errors.New("original failure")
	previous := errors.New("previous failure")
	latest := errors.New("latest failure")

	state := State{
		snapshot: Snapshot{
			Count: math.MaxUint64 - 1,
			First: first,
			Last:  previous,
		},
	}

	state.Record(previous)

	if got := state.Snapshot().Count; got != math.MaxUint64 {
		t.Errorf("counter = %d; want maximum uint64", got)
	}

	for range 3 {
		state.Record(latest)
	}

	got := state.Snapshot()

	if got.Count != math.MaxUint64 {
		t.Errorf("counter overflowed: %d", got.Count)
	}

	if !errors.Is(got.First, first) {
		t.Error("saturation changed first error")
	}

	if !errors.Is(got.Last, latest) {
		t.Error("saturation prevented last-error update")
	}
}

func TestState_SnapshotIsolation(t *testing.T) {
	var state State

	first := errors.New("first failure")
	second := errors.New("second failure")

	state.Record(first)

	original := state.Snapshot()

	state.Record(second)

	if original.Count != 1 ||
		!errors.Is(original.First, first) ||
		!errors.Is(original.Last, first) {
		t.Errorf("later observation changed old snapshot: %+v",
			original)
	}

	original.Count = 0
	original.First = nil
	original.Last = nil

	current := state.Snapshot()

	if current.Count != 2 ||
		!errors.Is(current.First, first) ||
		!errors.Is(current.Last, second) {
		t.Errorf("snapshot mutation changed state: %+v", current)
	}
}

func TestState_IndependentInstances(t *testing.T) {
	var first State
	var second State

	firstFault := errors.New("first component failure")
	secondFault := errors.New("second component failure")

	first.Record(firstFault)

	if got := second.Snapshot(); got.Count != 0 {
		t.Errorf("first state affected second: %+v", got)
	}

	second.Record(secondFault)
	second.Record(secondFault)

	firstSnapshot := first.Snapshot()
	secondSnapshot := second.Snapshot()

	if firstSnapshot.Count != 1 ||
		!errors.Is(firstSnapshot.First, firstFault) ||
		!errors.Is(firstSnapshot.Last, firstFault) {
		t.Errorf("unexpected first state: %+v", firstSnapshot)
	}

	if secondSnapshot.Count != 2 ||
		!errors.Is(secondSnapshot.First, secondFault) ||
		!errors.Is(secondSnapshot.Last, secondFault) {
		t.Errorf("unexpected second state: %+v", secondSnapshot)
	}
}

func TestState_ConcurrentAccess(t *testing.T) {
	const (
		writers = 16
		readers = 8
		records = 256
	)

	var state State
	var group sync.WaitGroup

	first := errors.New("original failure")
	fault := errors.New("concurrent failure")

	state.Record(first)

	start := make(chan struct{})

	for range writers {
		group.Go(func() {
			<-start

			for range records {
				state.Record(fault)
			}
		})
	}

	for range readers {
		group.Go(func() {
			<-start

			var previous uint64

			for range records {
				got := state.Snapshot()

				if got.Count < previous {
					t.Errorf("counter regressed: %d -> %d",
						previous, got.Count)
				}

				if !errors.Is(got.First, first) {
					t.Error("concurrent observation changed first error")
				}

				switch {
				case got.Count == 1:
					if !errors.Is(got.Last, first) {
						t.Error("inconsistent initial snapshot")
					}

				case got.Count > 1:
					if !errors.Is(got.Last, fault) {
						t.Error("inconsistent concurrent snapshot")
					}

				default:
					t.Error("unexpected empty snapshot")
				}

				previous = got.Count
			}
		})
	}

	close(start)
	group.Wait()

	got := state.Snapshot()

	const want = 1 + writers*records

	if got.Count != want ||
		!errors.Is(got.First, first) ||
		!errors.Is(got.Last, fault) {
		t.Errorf("unexpected final concurrent state: %+v; want count %d",
			got, want)
	}
}
