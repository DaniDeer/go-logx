package filesink

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"testing"
)

type lifecycleBackend struct {
	data       bytes.Buffer
	writeCalls int
	closeCalls int

	writeLimit int
	writeErr   error
	closeErr   error
}

var _ Backend = (*lifecycleBackend)(nil)

func (b *lifecycleBackend) Write(p []byte) (int, error) {
	b.writeCalls++

	if b.writeLimit > 0 && len(p) > b.writeLimit {
		p = p[:b.writeLimit]
	}

	n, err := b.data.Write(p)

	return n, errors.Join(err, b.writeErr)
}

func (b *lifecycleBackend) Close() error {
	b.closeCalls++

	return b.closeErr
}

func TestManagedSink_Write(t *testing.T) {
	backend := &lifecycleBackend{}
	sink := newManagedSink(backend)

	for _, payload := range []string{
		"first\n",
		"second\n",
	} {
		n, err := sink.Write([]byte(payload))

		if n != len(payload) || err != nil {
			t.Fatalf("write = (%d, %v); want (%d, nil)",
				n, err, len(payload))
		}
	}

	if err := sink.Close(); err != nil {
		t.Fatal(err)
	}

	if got := backend.data.String(); got != "first\nsecond\n" {
		t.Errorf("backend output = %q", got)
	}

	if backend.writeCalls != 2 || backend.closeCalls != 1 {
		t.Errorf("backend writes=%d, closes=%d; want 2, 1",
			backend.writeCalls, backend.closeCalls)
	}
}

func TestManagedSink_PartialWrite(t *testing.T) {
	fault := errors.New("partial backend failure")

	backend := &lifecycleBackend{
		writeLimit: 3,
		writeErr:   fault,
	}

	sink := newManagedSink(backend)

	n, err := sink.Write([]byte("abcdef"))

	if n != 3 || !errors.Is(err, fault) {
		t.Errorf("write = (%d, %v); want (3, %v)",
			n, err, fault)
	}

	if got := backend.data.String(); got != "abc" {
		t.Errorf("accepted bytes = %q; want abc", got)
	}

	if backend.writeCalls != 1 {
		t.Error("managed sink retried a partial write")
	}

	_ = sink.Close()
}

func TestManagedSink_ShortWrite(t *testing.T) {
	backend := &lifecycleBackend{
		writeLimit: 2,
	}

	sink := newManagedSink(backend)

	n, err := sink.Write([]byte("abcdef"))

	if n != 2 || !errors.Is(err, io.ErrShortWrite) {
		t.Errorf("write = (%d, %v); want (2, io.ErrShortWrite)",
			n, err)
	}

	if backend.writeCalls != 1 {
		t.Error("managed sink retried a short write")
	}

	_ = sink.Close()
}

func TestManagedSink_IdempotentClose(t *testing.T) {
	backend := &lifecycleBackend{}
	sink := newManagedSink(backend)

	for i := 0; i < 3; i++ {
		if err := sink.Close(); err != nil {
			t.Fatalf("close %d: %v", i, err)
		}
	}

	if backend.closeCalls != 1 {
		t.Errorf("backend close calls = %d; want 1",
			backend.closeCalls)
	}
}

func TestManagedSink_CloseErrorPersistence(t *testing.T) {
	fault := errors.New("backend close failed")

	backend := &lifecycleBackend{
		closeErr: fault,
	}

	sink := newManagedSink(backend)

	first := sink.Close()

	if !errors.Is(first, fault) {
		t.Fatalf("first close = %v; want %v", first, fault)
	}

	for i := 0; i < 3; i++ {
		if err := sink.Close(); !errors.Is(err, first) {
			t.Errorf("close result = %v; want stored result %v",
				err, first)
		}
	}

	if backend.closeCalls != 1 {
		t.Errorf("backend close calls = %d; want 1",
			backend.closeCalls)
	}
}

func TestManagedSink_WriteAfterClose(t *testing.T) {
	for _, closeErr := range []error{
		nil,
		errors.New("backend close failed"),
	} {
		name := "successful close"
		if closeErr != nil {
			name = "failed close"
		}

		t.Run(name, func(t *testing.T) {
			backend := &lifecycleBackend{
				closeErr: closeErr,
			}

			sink := newManagedSink(backend)

			if err := sink.Close(); !errors.Is(err, closeErr) {
				t.Fatalf("close = %v; want %v", err, closeErr)
			}

			for _, payload := range [][]byte{
				[]byte("rejected"),
				nil,
			} {
				n, err := sink.Write(payload)

				if n != 0 || !errors.Is(err, fs.ErrClosed) {
					t.Errorf("write = (%d, %v); want (0, fs.ErrClosed)",
						n, err)
				}
			}

			if backend.writeCalls != 0 {
				t.Error("closed sink accessed the backend")
			}

			if backend.closeCalls != 1 {
				t.Error("unexpected backend close count")
			}
		})
	}
}
