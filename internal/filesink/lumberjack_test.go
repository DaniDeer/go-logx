package filesink

import (
	"bufio"
	"errors"
	"testing"
)

func TestLumberjackBackend_Close(t *testing.T) {
	flushFault := errors.New("buffer flush failed")
	closeFault := errors.New("backend close failed")

	tests := []struct {
		name     string
		writeErr error
		closeErr error
	}{
		{
			name: "successful cleanup",
		},
		{
			name:     "flush failure",
			writeErr: flushFault,
		},
		{
			name:     "close failure",
			closeErr: closeFault,
		},
		{
			name:     "combined failure",
			writeErr: flushFault,
			closeErr: closeFault,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			writer := &lifecycleBackend{
				writeErr: tc.writeErr,
				closeErr: tc.closeErr,
			}

			backend := &lumberjackBackend{
				writer:   writer,
				buffered: bufio.NewWriterSize(writer, bufferSize),
			}

			payload := []byte("buffered record")

			n, err := backend.Write(payload)
			if n != len(payload) || err != nil {
				t.Fatalf("buffered write = (%d, %v)", n, err)
			}

			if writer.writeCalls != 0 {
				t.Fatal("buffered write reached underlying writer")
			}

			err = backend.Close()

			if tc.writeErr == nil && tc.closeErr == nil {
				if err != nil {
					t.Errorf("cleanup = %v; want nil", err)
				}
			}

			if tc.writeErr != nil && !errors.Is(err, tc.writeErr) {
				t.Errorf("missing flush failure: %v", err)
			}

			if tc.closeErr != nil && !errors.Is(err, tc.closeErr) {
				t.Errorf("missing close failure: %v", err)
			}

			if writer.writeCalls != 1 {
				t.Errorf("flush writes = %d; want 1",
					writer.writeCalls)
			}

			if writer.closeCalls != 1 {
				t.Errorf("backend closes = %d; want 1",
					writer.closeCalls)
			}

			if tc.writeErr == nil {
				if got := writer.data.String(); got != string(payload) {
					t.Errorf("flushed bytes = %q; want %q",
						got, payload)
				}
			}
		})
	}
}
