package logx

import "github.com/DaniDeer/go-logx/internal/filesink"

// inertFileOperations supplies unused file control and diagnostic
// operations for focused logger integration tests.
type inertFileOperations struct{}

func (inertFileOperations) Flush() error    { return nil }
func (inertFileOperations) Sync() error     { return nil }
func (inertFileOperations) Rotate() error   { return nil }
func (inertFileOperations) Maintain() error { return nil }

func (inertFileOperations) DeliveryDiagnostics() filesink.FailureHistory {
	return filesink.FailureHistory{}
}

func (inertFileOperations) MaintenanceDiagnostics() filesink.FailureHistory {
	return filesink.FailureHistory{}
}
