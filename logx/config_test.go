package logx

import (
	"io"
	"testing"
	"time"

	"github.com/DaniDeer/go-logx/internal/filesink"
)

func TestDefaultFilePolicy_IndependentValues(t *testing.T) {
	first := DefaultFilePolicy()
	second := DefaultFilePolicy()

	first.Rotation.MaxBytes = 1
	first.Retention.MaxBackups = 1
	first.Compression = false
	first.Maintenance.Interval = 0
	first.Buffer.MaxBytes = 0

	if second != DefaultFilePolicy() {
		t.Error("default policy instances are not independent")
	}
}

func TestLoggerBackend_ExplicitPolicyMapping(t *testing.T) {
	tests := []struct {
		name   string
		policy FilePolicy
		want   filesink.Config
	}{
		{
			name:   "explicit zero policy",
			policy: FilePolicy{},
			want: filesink.Config{
				Filename: "test.log",
			},
		},
		{
			name: "custom policy",
			policy: FilePolicy{
				Rotation: RotationPolicy{
					MaxBytes: 4096,
				},
				Retention: RetentionPolicy{
					MaxBackups:    3,
					MaxAge:        48 * time.Hour,
					MaxTotalBytes: 16384,
				},
				Compression: true,
				Maintenance: MaintenancePolicy{
					Interval: 30 * time.Second,
				},
				Buffer: BufferPolicy{
					MaxBytes: 2048,
					MaxDelay: 250 * time.Millisecond,
				},
			},
			want: filesink.Config{
				Filename:            "test.log",
				MaxBytes:            4096,
				MaxBackups:          3,
				MaxAge:              48 * time.Hour,
				MaxTotalBytes:       16384,
				Compress:            true,
				MaintenanceInterval: 30 * time.Second,
				BufferMaxBytes:      2048,
				BufferMaxDelay:      250 * time.Millisecond,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var acquired filesink.Config

			result, err := newLogger(
				Config{
					File: &FileConfig{
						Filename: "test.log",
						Policy:   &tt.policy,
					},
				},
				io.Discard,
				func(config filesink.Config) (filesink.Backend, error) {
					acquired = config

					return &fakeFileBackend{}, nil
				},
			)
			if err != nil {
				t.Fatal(err)
			}

			t.Cleanup(func() {
				if err := result.Cleanup(); err != nil {
					t.Error(err)
				}
			})

			if acquired != tt.want {
				t.Errorf("configuration = %+v; want %+v",
					acquired, tt.want)
			}
		})
	}
}
