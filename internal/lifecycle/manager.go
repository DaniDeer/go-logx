// Package lifecycle coordinates cleanup of explicitly owned resources.
package lifecycle

import (
	"errors"
	"io/fs"
	"sync"
)

// Cleanup releases one owned resource.
//
// A cleanup callback must return normally and must not recursively
// close its own manager or wait for that manager to finish closing.
type Cleanup func() error

// Manager coordinates resource ownership and cleanup.
//
// Its zero value is open and ready for use. A Manager must not be
// copied after first use.
type Manager struct {
	mu sync.Mutex

	callbacks []Cleanup
	done      chan struct{}
	result    error
}

// Register transfers responsibility for a cleanup action to the
// manager.
//
// On failure, responsibility remains with the caller. Registrations
// are rejected after cleanup starts.
func (m *Manager) Register(cleanup Cleanup) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.done != nil {
		return fs.ErrClosed
	}

	if cleanup == nil {
		return fs.ErrInvalid
	}

	m.callbacks = append(m.callbacks, cleanup)

	return nil
}

// Close releases all registered resources in reverse acquisition order.
//
// Callbacks execute outside the manager mutex. Every callback is
// attempted even if an earlier callback returns an error.
//
// Concurrent and subsequent callers observe the same completed
// cleanup result. Close does not impose a timeout on callbacks.
func (m *Manager) Close() error {
	m.mu.Lock()

	if m.done != nil {
		done := m.done
		m.mu.Unlock()

		<-done

		return m.result
	}

	done := make(chan struct{})
	m.done = done

	callbacks := m.callbacks
	m.callbacks = nil

	m.mu.Unlock()

	var errs []error

	for i := len(callbacks) - 1; i >= 0; i-- {
		if err := callbacks[i](); err != nil {
			errs = append(errs, err)
		}
	}

	result := errors.Join(errs...)

	m.result = result
	close(done)

	return result
}
