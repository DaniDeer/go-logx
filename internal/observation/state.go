// Package observation preserves bounded diagnostic evidence of
// failed logging operations.
package observation

import (
	"math"
	"sync"
)

// Snapshot describes observed failures at a consistent point in time.
//
// Count represents failed observed operations and saturates at
// math.MaxUint64.
//
// First and Last refer to observation order. Error objects are
// retained by reference and must be treated as read-only.
type Snapshot struct {
	Count uint64
	First error
	Last  error
}

// State retains bounded, concurrency-safe failure observations.
//
// Its zero value is ready for use. A State must not be copied
// after first use.
type State struct {
	mu sync.Mutex

	snapshot Snapshot
}

// Record retains a non-nil error without formatting or resolving it.
//
// The first error remains unchanged. The last error is updated even
// after the counter has saturated.
func (s *State) Record(err error) {
	if err == nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.snapshot.Count == 0 {
		s.snapshot.First = err
	}

	if s.snapshot.Count < math.MaxUint64 {
		s.snapshot.Count++
	}

	s.snapshot.Last = err
}

// Snapshot returns a consistent value copy of the observation state.
//
// Retained error objects are not recursively copied.
func (s *State) Snapshot() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.snapshot
}
