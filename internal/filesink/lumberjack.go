package filesink

import (
	"bufio"
	"errors"
	"fmt"
	"time"

	"gopkg.in/natefinch/lumberjack.v2"
)

const (
	bytesPerMiB = 1024 * 1024
	day         = 24 * time.Hour
	bufferSize  = 8192
)

type lumberjackBackend struct {
	writer   Backend
	buffered *bufio.Writer
}

var _ Backend = (*lumberjackBackend)(nil)

// NewLumberjack creates the existing buffered Lumberjack backend.
//
// Lumberjack opens its active file lazily. Successful construction
// does not establish that the configured file can be opened.
func NewLumberjack(config Config) (Backend, error) {
	writer := &lumberjack.Logger{
		Filename:   config.Filename,
		MaxSize:    int(config.MaxBytes / bytesPerMiB),
		MaxBackups: config.MaxBackups,
		MaxAge:     int(config.MaxAge / day),
		Compress:   config.Compress,
	}

	return &lumberjackBackend{
		writer:   writer,
		buffered: bufio.NewWriterSize(writer, bufferSize),
	}, nil
}

func (b *lumberjackBackend) Write(p []byte) (int, error) {
	return b.buffered.Write(p)
}

func (b *lumberjackBackend) Close() error {
	flushErr := b.buffered.Flush()
	if flushErr != nil {
		flushErr = fmt.Errorf("flush log buffer: %w", flushErr)
	}

	closeErr := b.writer.Close()

	return errors.Join(flushErr, closeErr)
}
