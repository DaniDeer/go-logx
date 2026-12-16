package logx

import "log/slog"

// Result contains the initialized logger and its associated
// lifecycle, diagnostic, and optional file control handles.
//
// A successful initialization always provides Logger, Cleanup,
// and Diagnostics. File is nil when file output is disabled.
type Result struct {
	Logger      *slog.Logger
	Cleanup     Cleanup
	Diagnostics *Diagnostics
	File        *FileControl
}
