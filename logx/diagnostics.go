package logx

import (
	"github.com/DaniDeer/go-logx/internal/filesink"
	"github.com/DaniDeer/go-logx/internal/observation"
)

// FailureHistory describes bounded historical failure evidence.
//
// Count saturates at the maximum uint64 value.
// First and Last refer to observation order.
// Retained error objects must be treated as immutable.
type FailureHistory struct {
	Count uint64
	First error
	Last  error
}

// ConsoleDiagnostics describes console handler delivery failures.
//
// Enabled describes configuration, not current health.
type ConsoleDiagnostics struct {
	Enabled  bool
	Delivery FailureHistory
}

// FileDiagnostics describes independent file output failure domains.
//
// Enabled describes configuration, not resource lifecycle or health.
type FileDiagnostics struct {
	Enabled          bool
	Delivery         FailureHistory
	BufferedDelivery FailureHistory
	Maintenance      FailureHistory
}

// DiagnosticSnapshot contains independent diagnostic histories.
//
// The histories are not captured as one globally atomic operation.
// A failure may be represented in multiple domains. Counts must not
// be interpreted as a count of lost log records.
type DiagnosticSnapshot struct {
	Console ConsoleDiagnostics
	File    FileDiagnostics
}

// Diagnostics provides read-only access to historical logging failures.
//
// Its zero value describes a logger without configured outputs.
// Diagnostics remains available after logger cleanup.
type Diagnostics struct {
	console *observation.State
	file    *observation.State
	backend filesink.Backend
}

// Snapshot returns a value copy of the current diagnostic histories.
//
// Snapshot does not reset counters or recursively copy error objects.
func (d *Diagnostics) Snapshot() DiagnosticSnapshot {
	var snapshot DiagnosticSnapshot

	if d.console != nil {
		snapshot.Console = ConsoleDiagnostics{
			Enabled:  true,
			Delivery: FailureHistory(d.console.Snapshot()),
		}
	}

	if d.file != nil {
		snapshot.File.Enabled = true
		snapshot.File.Delivery = FailureHistory(d.file.Snapshot())
	}

	if d.backend != nil {
		snapshot.File.BufferedDelivery = FailureHistory(
			d.backend.DeliveryDiagnostics(),
		)

		snapshot.File.Maintenance = FailureHistory(
			d.backend.MaintenanceDiagnostics(),
		)
	}

	return snapshot
}
