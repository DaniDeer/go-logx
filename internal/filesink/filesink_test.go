package filesink

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/DaniDeer/go-logx/internal/testutil"
)

func TestNewFileSink_EagerAcquisition(t *testing.T) {
	filename := filepath.Join(testutil.TempDir(t), "application.log")

	sink, err := NewFileSink(Config{
		Filename: filename,
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := sink.Close(); err != nil {
			t.Error(err)
		}
	})

	info, err := os.Stat(filename)
	if err != nil {
		t.Fatalf("active file was not acquired eagerly: %v", err)
	}

	if !info.Mode().IsRegular() {
		t.Fatal("active file is not a regular file")
	}

	if info.Size() != 0 {
		t.Errorf("initial file size = %d; want 0", info.Size())
	}
}

func TestNewFileSink_InvalidConfiguration(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Config)
	}{
		{
			name: "empty filename",
			mutate: func(c *Config) {
				c.Filename = ""
			},
		},
		{
			name: "negative rotation limit",
			mutate: func(c *Config) {
				c.MaxBytes = -1
			},
		},
		{
			name: "negative backup limit",
			mutate: func(c *Config) {
				c.MaxBackups = -1
			},
		},
		{
			name: "negative archive age",
			mutate: func(c *Config) {
				c.MaxAge = -time.Second
			},
		},
		{
			name: "negative archive size limit",
			mutate: func(c *Config) {
				c.MaxTotalBytes = -1
			},
		},
		{
			name: "negative maintenance interval",
			mutate: func(c *Config) {
				c.MaintenanceInterval = -time.Second
			},
		},
		{
			name: "negative buffer capacity",
			mutate: func(c *Config) {
				c.BufferMaxBytes = -1
			},
		},
		{
			name: "negative delivery delay",
			mutate: func(c *Config) {
				c.BufferMaxBytes = 8192
				c.BufferMaxDelay = -time.Second
			},
		},
		{
			name: "delivery delay without buffer",
			mutate: func(c *Config) {
				c.BufferMaxDelay = time.Second
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filename := filepath.Join(testutil.TempDir(t), "application.log")

			config := Config{
				Filename: filename,
			}

			tt.mutate(&config)

			sink, err := NewFileSink(config)

			if sink != nil {
				_ = sink.Close()
				t.Fatal("invalid configuration returned a backend")
			}

			if err == nil {
				t.Fatal("invalid configuration was accepted")
			}

			if _, err := os.Stat(filename); !os.IsNotExist(err) {
				t.Errorf("unexpected active file state: %v", err)
			}
		})
	}
}

func TestNewFileSink_Delivery(t *testing.T) {
	tests := []struct {
		name     string
		maxBytes int
		interval time.Duration
	}{
		{
			name: "direct record delivery",
		},
		{
			name:     "buffered record delivery",
			maxBytes: 8192,
		},
		{
			name:     "managed buffered delivery",
			maxBytes: 8192,
			interval: time.Hour,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filename := filepath.Join(testutil.TempDir(t), "application.log")

			sink, err := NewFileSink(Config{
				Filename:            filename,
				BufferMaxBytes:      tt.maxBytes,
				MaintenanceInterval: tt.interval,
			})
			if err != nil {
				t.Fatal(err)
			}

			t.Cleanup(func() {
				if err := sink.Close(); err != nil {
					t.Error(err)
				}
			})

			first := []byte("{\"message\":\"first\"}\n")
			second := []byte("{\"message\":\"second\"}\n")

			n, err := sink.Write(first)
			if n != len(first) || err != nil {
				t.Fatalf("write = (%d, %v)", n, err)
			}

			if tt.maxBytes > 0 {
				data, err := os.ReadFile(filename) //nolint:gosec // G304: path is confined to t.TempDir with a constant filename.
				if err != nil {
					t.Fatal(err)
				}

				if len(data) != 0 {
					t.Fatal("buffered write was delivered prematurely")
				}
			}

			if err := sink.Flush(); err != nil {
				t.Fatal(err)
			}

			data, err := os.ReadFile(filename) //nolint:gosec // G304: path is confined to t.TempDir with a constant filename.
			if err != nil {
				t.Fatal(err)
			}

			if string(data) != string(first) {
				t.Errorf("flushed output = %q; want %q", data, first)
			}

			n, err = sink.Write(second)
			if n != len(second) || err != nil {
				t.Fatalf("write = (%d, %v)", n, err)
			}

			if err := sink.Sync(); err != nil {
				t.Fatal(err)
			}

			data, err = os.ReadFile(filename) //nolint:gosec // G304: path is confined to t.TempDir with a constant filename.
			if err != nil {
				t.Fatal(err)
			}

			want := string(first) + string(second)
			if string(data) != want {
				t.Errorf("synchronized output = %q; want %q", data, want)
			}

			if err := sink.Rotate(); err != nil {
				t.Fatal(err)
			}

			if err := sink.Maintain(); err != nil {
				t.Fatal(err)
			}

			data, err = os.ReadFile(filename) //nolint:gosec // G304: path is confined to t.TempDir with a constant filename.
			if err != nil {
				t.Fatal(err)
			}

			if len(data) != 0 {
				t.Errorf("rotated active file is not empty: %q", data)
			}

			if got := sink.DeliveryDiagnostics(); got != (FailureHistory{}) {
				t.Errorf("unexpected delivery diagnostics: %+v", got)
			}

			if got := sink.MaintenanceDiagnostics(); got != (FailureHistory{}) {
				t.Errorf("unexpected maintenance diagnostics: %+v", got)
			}

			n, err = sink.Write(first)
			if n != len(first) || err != nil {
				t.Fatalf("write after rotation = (%d, %v)", n, err)
			}

			if err := sink.Close(); err != nil {
				t.Fatal(err)
			}

			data, err = os.ReadFile(filename) //nolint:gosec // G304: path is confined to t.TempDir with a constant filename.
			if err != nil {
				t.Fatal(err)
			}

			if string(data) != string(first) {
				t.Errorf("final output = %q; want %q", data, first)
			}
		})
	}
}
