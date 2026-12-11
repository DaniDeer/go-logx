package observation

import "errors"

// Err returns bounded diagnostic evidence of observed failures.
//
// A single observation contributes its original error once.
// Multiple observations contribute the first and last errors.
// Intermediate failures are represented only by Count.
//
// Repeated observations of the same error may contribute that
// error twice. Error identity is not used for deduplication.
func (s Snapshot) Err() error {
	switch s.Count {
	case 0:
		return nil
	case 1:
		return s.First
	default:
		return errors.Join(s.First, s.Last)
	}
}
