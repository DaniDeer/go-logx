// Package filesink isolates file sink dependencies and resource
// lifecycle management from the public logger factory.
package filesink

import (
	"io"
	"time"
)

// Backend is the minimal contract required for file log delivery.
//
// A backend is owned by the component that acquires it.
// Concurrency and lifecycle guarantees are provided by the managed
// sink rather than assumed from a third-party implementation.
type Backend interface {
	io.WriteCloser
}

// Config describes file sink settings independently of a concrete
// backend dependency.
//
// Adapters are responsible for translating supported settings and
// their units into the corresponding backend configuration.
type Config struct {
	Filename   string
	MaxBytes   int64
	MaxBackups int
	MaxAge     time.Duration
	Compress   bool
}

// Factory acquires a backend for the supplied configuration.
//
// On success, ownership transfers to the caller. On failure, the
// factory returns no backend and releases any partially acquired
// resources before returning.
type Factory func(Config) (Backend, error)
