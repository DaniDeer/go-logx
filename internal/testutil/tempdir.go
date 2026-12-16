package testutil

import (
	"path/filepath"
	"testing"
)

// TempDir returns a test-owned temporary directory with resolved
// symbolic path components. Cleanup remains owned by testing.TB.
//
// Use only for controlled test fixtures, never for application paths.
func TempDir(t testing.TB) string {
	t.Helper()

	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("resolve temporary directory: %v", err)
	}

	return dir
}
