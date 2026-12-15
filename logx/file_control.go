package logx

import (
	"io/fs"

	"github.com/DaniDeer/go-logx/internal/filesink"
)

// FileControl provides explicit operations on a configured file sink.
//
// Its zero value represents a closed file sink. Operations after
// logger cleanup return fs.ErrClosed.
//
// FileControl does not own the underlying resource. Resource release
// remains the exclusive responsibility of logger Cleanup.
type FileControl struct {
	backend filesink.Backend
}

// Flush requests delivery of pending buffered records without
// a separate synchronization operation.
func (c *FileControl) Flush() error {
	if c.backend == nil {
		return fs.ErrClosed
	}

	return c.backend.Flush()
}

// Sync delivers pending buffered records and synchronizes the
// active file. It does not establish archive or directory durability.
func (c *FileControl) Sync() error {
	if c.backend == nil {
		return fs.ErrClosed
	}

	return c.backend.Sync()
}

// Rotate delivers pending buffered records before requesting
// explicit file rotation.
func (c *FileControl) Rotate() error {
	if c.backend == nil {
		return fs.ErrClosed
	}

	return c.backend.Rotate()
}

// Maintain requests archive maintenance according to the
// configured retention and compression policy.
func (c *FileControl) Maintain() error {
	if c.backend == nil {
		return fs.ErrClosed
	}

	return c.backend.Maintain()
}
