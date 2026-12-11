package logx

import "github.com/DaniDeer/go-logx/internal/observation"

// SinkDiagnostics describes historical delivery failures for one
// configured output component.
//
// Enabled describes configuration, not resource lifecycle or current
// health. Count saturates at the maximum uint64 value.
//
// First and Last refer to observation order. Applications must treat
// retained error objects as read-only.
type SinkDiagnostics struct {
	Enabled bool
	Count   uint64
	First   error
	Last    error
}

// DiagnosticSnapshot contains independent, consistent snapshots of
// the console and file observation states.
//
// The component snapshots are not captured as one globally atomic
// operation.
type DiagnosticSnapshot struct {
	Console SinkDiagnostics
	File    SinkDiagnostics
}

// Diagnostics provides read-only access to historical logging failures.
//
// Its zero value describes a logger without configured output components.
// Diagnostics remains available after logger cleanup.
type Diagnostics struct {
	console *observation.State
	file    *observation.State
}

// Snapshot returns a value copy of the current diagnostic state.
//
// Snapshot does not reset counters or recursively copy error objects.
func (d *Diagnostics) Snapshot() DiagnosticSnapshot {
	return DiagnosticSnapshot{
		Console: snapshotSink(d.console),
		File:    snapshotSink(d.file),
	}
}

func snapshotSink(state *observation.State) SinkDiagnostics {
	if state == nil {
		return SinkDiagnostics{}
	}

	snapshot := state.Snapshot()

	return SinkDiagnostics{
		Enabled: true,
		Count:   snapshot.Count,
		First:   snapshot.First,
		Last:    snapshot.Last,
	}
}
