package main

import (
	"context"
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
	ID    string `json:"id"`
	Email string `json:"email"`
}

func main() {

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	httpPort := flag.Int("port", 8080, "port to listen on")
	flag.Parse()

	status := run(ctx, *httpPort)
	cancel()
	os.Exit(status)
}

func run(ctx context.Context, httpPort int) int {

	// Initialize the logger with the desired configuration.
	// If initialization fails, print the error to stderr and exit with a non-zero status code.
	logger, cleanup, err := logx.New(logx.Config{
		Level:       slog.LevelDebug,
		AddSource:   true,
		Console:     true,
		ConsoleJSON: false,
		File:        "service.log",
		FileLevel:   slog.LevelInfo,
	})

	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize logger: %v\n", err)
		return 1
	}

	defer func() {
		if err := cleanup(); err != nil {
			fmt.Fprintf(os.Stderr, "failed to clean up logger: %v\n", err)
		}
	}()

	srv := NewServer(httpPort, logger)

	serverErrors := make(chan error, 1)

	go func() {
		logger.Debug("starting http server")
		serverErrors <- srv.Start()
	}()

	select {
	case err := <-serverErrors:
		if err != nil {
			logger.Error("http server failed", slog.Any("error", err))
			return 1
		}
		return 0
	case <-ctx.Done():
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.WithoutCancel(ctx),
		5*time.Second,
	)
	defer shutdownCancel()

	logger.Debug("shutting down http server")

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("http server shutdown failed", slog.Any("error", err))

		if closeErr := srv.httpServer.Close(); closeErr != nil {
			logger.Error("http server close failed", slog.Any("error", closeErr))
		}

		if err := <-serverErrors; err != nil {
			logger.Error("http server failed", slog.Any("error", err))
		}
		return 1
	}

	if err := <-serverErrors; err != nil {
		logger.Error("http server failed", slog.Any("error", err))
		return 1
	}

	logger.Debug("http server shutdown complete")
	return 0
}
