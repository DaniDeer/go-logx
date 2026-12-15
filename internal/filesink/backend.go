// Package filesink isolates file sink dependencies from the
// public logging API.
package filesink

import (
	"io"
	"time"
)

// Backend defines the file sink operations required by the
// logging integration.
//
// The backend owns operation synchronization, delivery,
// maintenance, and its internal resource lifecycle.
type Backend interface {
	io.WriteCloser

	Flush() error
	Sync() error
	Rotate() error
	Maintain() error

	DeliveryDiagnostics() FailureHistory
	MaintenanceDiagnostics() FailureHistory
}

// FailureHistory represents bounded backend failure evidence.
type FailureHistory struct {
	Count uint64
	First error
	Last  error
}

// Config describes file sink policy independently of concrete
// backend dependency types.
type Config struct {
	Filename            string
	MaxBytes            int64
	MaxBackups          int
	MaxAge              time.Duration
	MaxTotalBytes       int64
	Compress            bool
	MaintenanceInterval time.Duration
	BufferMaxBytes      int
	BufferMaxDelay      time.Duration
}

// Factory acquires a backend for the supplied configuration.
//
// On success, ownership transfers to the caller. On failure,
// the factory releases any partially acquired resources.
type Factory func(Config) (Backend, error)
