// Package main demonstrates logger configuration and structured errors.
//
// Run with -json for JSON console output and -file app.log
// to additionally write JSON records to a file.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/DaniDeer/go-logx/errx"
	"github.com/DaniDeer/go-logx/logx"
)

func main() {
	os.Exit(execute())
}

func execute() (status int) {
	jsonOutput := flag.Bool("json", false, "use JSON console output")
	logFile := flag.String("file", "", "optional JSON log file")
	flag.Parse()

	logger, cleanup, err := logx.New(logx.Config{
		Level:       slog.LevelDebug,
		Console:     true,
		ConsoleJSON: *jsonOutput,
		File:        *logFile,
		FileLevel:   slog.LevelInfo,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "initialize logger: %v\n", err)
		return 1
	}

	defer func() {
		if err := cleanup(); err != nil {
			fmt.Fprintf(os.Stderr, "clean up logger: %v\n", err)
			status = 1
		}
	}()

	logger.Info("application started")
	logger.Debug("debug event")

	// Demonstrate a structured diagnostic error.
	err = errx.Wrap(
		errors.New("database timeout"),
		"purchase failed",
		"purchase_id", "p-123",
	)

	logger.Error("example failure", slog.Any("error", err))
	logger.Info("example completed")

	return 0
}
