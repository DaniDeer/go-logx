package filesink

import (
	"io"
	"io/fs"
	"sync"
)

// ManagedSink owns a backend and serializes its write and close
// operations.
//
// Its zero value is closed. A ManagedSink must not be copied after
// first use.
type ManagedSink struct {
	mu sync.Mutex

	backend  Backend
	closeErr error
}

var _ Backend = (*ManagedSink)(nil)

// newManagedSink takes exclusive ownership of an acquired backend.
func newManagedSink(backend Backend) *ManagedSink {
	return &ManagedSink{
		backend: backend,
	}
}

// Write forwards a single write to the owned backend.
//
// Partial writes are not retried. A short write without an error
// is normalized to io.ErrShortWrite.
func (s *ManagedSink) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.backend == nil {
		return 0, fs.ErrClosed
	}

	n, err := s.backend.Write(p)
	if n < len(p) && err == nil {
		err = io.ErrShortWrite
	}

	return n, err
}

// Close releases the owned backend exactly once.
//
// The sink becomes permanently closed, including when backend
// cleanup fails. Subsequent calls return the stored result.
func (s *ManagedSink) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.backend == nil {
		return s.closeErr
	}

	backend := s.backend
	s.backend = nil

	s.closeErr = backend.Close()

	return s.closeErr
}
