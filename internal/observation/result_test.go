package observation

import (
	"errors"
	"strings"
	"testing"
)

func TestSnapshotErr_Empty(t *testing.T) {
	var state State

	if err := state.Snapshot().Err(); err != nil {
		t.Errorf("empty snapshot error = %v; want nil", err)
	}
}

func TestSnapshotErr_SingleFailure(t *testing.T) {
	var state State

	fault := errors.New("unique delivery failure")

	state.Record(fault)

	err := state.Snapshot().Err()

	if !errors.Is(err, fault) {
		t.Fatalf("snapshot error = %v; want %v", err, fault)
	}

	if got := strings.Count(err.Error(), fault.Error()); got != 1 {
		t.Errorf("failure occurrences = %d; want 1", got)
	}
}

func TestSnapshotErr_BoundedHistory(t *testing.T) {
	var state State

	first := errors.New("first failure")
	middle := errors.New("intermediate failure")
	last := errors.New("last failure")

	state.Record(first)

	for range 1000 {
		state.Record(middle)
	}

	state.Record(last)

	snapshot := state.Snapshot()
	err := snapshot.Err()

	if snapshot.Count != 1002 {
		t.Errorf("count = %d; want 1002", snapshot.Count)
	}

	if !errors.Is(err, first) || !errors.Is(err, last) {
		t.Errorf("missing bounded error evidence: %v", err)
	}

	if errors.Is(err, middle) {
		t.Error("snapshot error retained intermediate failure")
	}
}

func TestSnapshotErr_RepeatedFailure(t *testing.T) {
	var state State

	fault := errors.New("repeated delivery failure")

	for range 1000 {
		state.Record(fault)
	}

	err := state.Snapshot().Err()

	if !errors.Is(err, fault) {
		t.Fatalf("snapshot error = %v; want %v", err, fault)
	}

	if got := strings.Count(err.Error(), fault.Error()); got != 2 {
		t.Errorf("failure occurrences = %d; want 2", got)
	}
}

func TestSnapshotErr_IndependentOfLaterObservations(t *testing.T) {
	var state State

	first := errors.New("original failure")
	late := errors.New("later failure")

	state.Record(first)

	snapshot := state.Snapshot()

	state.Record(late)

	err := snapshot.Err()

	if !errors.Is(err, first) || errors.Is(err, late) {
		t.Errorf("snapshot changed after observation: %v", err)
	}
}
