package filesink

import (
	backend "github.com/DaniDeer/go-filesink"
)

type fileBackend struct {
	*backend.Sink
}

var _ Backend = (*fileBackend)(nil)

// NewFileSink acquires a record-oriented file sink.
//
// Delivery, maintenance, synchronization, and resource lifecycle
// remain exclusively owned by go-filesink.
func NewFileSink(config Config) (Backend, error) {
	policy := backend.Config{
		Filename: config.Filename,
		MaxBytes: config.MaxBytes,
		Retention: backend.RetentionPolicy{
			MaxBackups:    config.MaxBackups,
			MaxAge:        config.MaxAge,
			MaxTotalBytes: config.MaxTotalBytes,
		},
		Gzip:      config.Compress,
		WriteMode: backend.WriteModeRecord,
		Buffer: backend.BufferPolicy{
			MaxBytes: config.BufferMaxBytes,
			MaxDelay: config.BufferMaxDelay,
		},
	}

	var sink *backend.Sink
	var err error

	if config.MaintenanceInterval == 0 {
		sink, err = backend.Open(policy)
	} else {
		sink, err = backend.OpenManaged(
			policy,
			config.MaintenanceInterval,
		)
	}

	if err != nil {
		return nil, err
	}

	return &fileBackend{Sink: sink}, nil
}

func (b *fileBackend) DeliveryDiagnostics() FailureHistory {
	return FailureHistory(b.Sink.DeliveryDiagnostics())
}

func (b *fileBackend) MaintenanceDiagnostics() FailureHistory {
	return FailureHistory(b.Sink.MaintenanceDiagnostics())
}
