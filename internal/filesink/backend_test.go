package filesink

import "bytes"

// inertBackend supplies unused operations for acquisition tests.
type inertBackend struct{}

func (inertBackend) Flush() error    { return nil }
func (inertBackend) Sync() error     { return nil }
func (inertBackend) Rotate() error   { return nil }
func (inertBackend) Maintain() error { return nil }

func (inertBackend) DeliveryDiagnostics() FailureHistory {
	return FailureHistory{}
}

func (inertBackend) MaintenanceDiagnostics() FailureHistory {
	return FailureHistory{}
}

type lifecycleBackend struct {
	inertBackend

	data       bytes.Buffer
	writeCalls int
	closeCalls int
}

var _ Backend = (*lifecycleBackend)(nil)

func (b *lifecycleBackend) Write(p []byte) (int, error) {
	b.writeCalls++

	return b.data.Write(p)
}

func (b *lifecycleBackend) Close() error {
	b.closeCalls++

	return nil
}
