package logx

import (
	"log/slog"
	"time"
)

// BuildInfo holds build-time metadata injected via -ldflags.
// When set in Config.Build, all log lines carry a "build" group
// containing these fields and the Go runtime version.
type BuildInfo struct {
	Version string
	Commit  string
	Date    string
}

// Config describes logger outputs and static enrichment.
// Nil output configurations disable their respective outputs.
// The zero value produces a valid no-op logger.
type Config struct {
	Console      *ConsoleConfig
	File         *FileConfig
	DefaultAttrs []slog.Attr
	Build        *BuildInfo
}

// ConsoleConfig describes console filtering and formatting.
// The zero value selects text output at INFO level without
// source information.
type ConsoleConfig struct {
	Level     slog.Level
	AddSource bool
	JSON      bool
}

// FileConfig describes structured JSON file output.
// Filename is required. Its parent directory must already exist.
// Symbolic links in the parent path and at the active file are rejected.
// Relative filenames are resolved against the working directory at
// acquisition. A nil Policy selects DefaultFilePolicy.
type FileConfig struct {
	Filename  string
	Level     slog.Level
	AddSource bool
	Policy    *FilePolicy
}

// FilePolicy describes file sink behavior independently of
// the underlying backend.
//
// An explicit zero value selects direct record delivery without
// automatic rotation, retention, compression, or scheduled
// maintenance. Explicit policies are not merged with defaults.
type FilePolicy struct {
	Rotation    RotationPolicy
	Retention   RetentionPolicy
	Compression bool
	Maintenance MaintenancePolicy
	Buffer      BufferPolicy
}

// RotationPolicy configures automatic file rotation.
type RotationPolicy struct {
	// MaxBytes is the active file rotation threshold in bytes.
	// Zero disables automatic rotation.
	MaxBytes int64
}

// RetentionPolicy configures completed archive retention.
// Zero values disable their respective limits.
type RetentionPolicy struct {
	MaxBackups    int
	MaxAge        time.Duration
	MaxTotalBytes int64
}

// MaintenancePolicy configures backend maintenance scheduling.
type MaintenancePolicy struct {
	// Interval selects periodic maintenance when positive.
	// Zero selects manual maintenance.
	Interval time.Duration
}

// BufferPolicy configures backend-owned record buffering.
type BufferPolicy struct {
	// MaxBytes bounds pending buffered payload bytes.
	// Zero selects direct record delivery.
	MaxBytes int

	// MaxDelay enables timed delivery when positive and requires
	// positive MaxBytes. It is a scheduling objective, not a deadline.
	MaxDelay time.Duration
}

// DefaultFilePolicy returns an independent default file policy.
func DefaultFilePolicy() FilePolicy {
	return FilePolicy{
		Rotation: RotationPolicy{
			MaxBytes: 100 * 1024 * 1024,
		},
		Retention: RetentionPolicy{
			MaxBackups: 5,
			MaxAge:     30 * 24 * time.Hour,
		},
		Compression: true,
		Maintenance: MaintenancePolicy{
			Interval: time.Minute,
		},
		Buffer: BufferPolicy{
			MaxBytes: 32 * 1024,
			MaxDelay: time.Second,
		},
	}
}

// resolveFilePolicy selects the default policy when no explicit
// policy is provided. Explicit policies are captured by value
// without merging individual fields with defaults.
func resolveFilePolicy(policy *FilePolicy) FilePolicy {
	if policy == nil {
		return DefaultFilePolicy()
	}

	return *policy
}
