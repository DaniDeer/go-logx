// Package main demonstrates context-aware logging in an HTTP service.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/DaniDeer/go-logx/logx"
)

type User struct {
	ID string
}

func main() {
	os.Exit(execute())
}

func execute() int {
	port := flag.Int("port", 8080, "loopback HTTP port")
	jsonOutput := flag.Bool("json", false, "use JSON console output")
	logFile := flag.String("file", "", "optional JSON log file")
	flag.Parse()

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer cancel()

	return run(ctx, *port, *jsonOutput, *logFile)
}

func run(
	ctx context.Context,
	port int,
	jsonOutput bool,
	logFile string,
) (status int) {
	config := logx.Config{
		Console: &logx.ConsoleConfig{Level: slog.LevelDebug, JSON: jsonOutput},
		DefaultAttrs: []slog.Attr{
			slog.String("service", "http-example"),
		},
	}
	if logFile != "" {
		config.File = &logx.FileConfig{Filename: logFile, Level: slog.LevelInfo}
	}
	result, err := logx.New(config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "initialize logger: %v\n", err)
		return 1
	}

	logger := result.Logger

	defer func() {
		if err := result.Cleanup(); err != nil {
			fmt.Fprintf(os.Stderr, "clean up logger: %v\n", err)
			status = 1
		}
	}()

	srv := NewServer(port, logger)

	if err := runServer(ctx, srv, 5*time.Second); err != nil {
		logger.Error("service failed", slog.Any("error", err))
		return 1
	}

	logger.Info("service stopped")

	return 0
}

func runServer(
	ctx context.Context,
	srv *server,
	gracePeriod time.Duration,
) error {
	serverErrors := make(chan error, 1)

	go func() {
		serverErrors <- srv.Start()
	}()

	var serveErr error
	serverDone := false

	select {
	case serveErr = <-serverErrors:
		serverDone = true
	case <-ctx.Done():
	}

	// Shutdown must also run when serving ends unexpectedly.
	shutdownCtx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx),
		gracePeriod,
	)
	defer cancel()

	shutdownErr := srv.Shutdown(shutdownCtx)

	if !serverDone {
		serveErr = <-serverErrors
	}

	return errors.Join(serveErr, shutdownErr)
}
