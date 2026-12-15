// Package main demonstrates service identity and build metadata.
//
// Build metadata can be injected through linker flags:
//
//	go build -ldflags "-X main.version=v1.2.3 -X main.commit=abc123 -X main.date=2026-12-11T00:00:00Z" ./examples/build-info/
//
// When available, embedded VCS metadata supplies missing commit and date values.
package main

import (
	"fmt"
	"log/slog"
	"os"
	"runtime/debug"

	"github.com/DaniDeer/go-logx/logx"
)

var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

func main() {
	os.Exit(execute())
}

func execute() (status int) {
	result, err := logx.New(logx.Config{
		Console: &logx.ConsoleConfig{JSON: true},
		DefaultAttrs: []slog.Attr{
			slog.String("service", "order-api"),
			slog.String("environment", "development"),
		},
		Build: buildInfo(),
	})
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

	logger.Info("service started")
	logger.Info("service stopped")

	return 0
}

func buildInfo() *logx.BuildInfo {
	info := &logx.BuildInfo{
		Version: version,
		Commit:  commit,
		Date:    date,
	}

	if embedded, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range embedded.Settings {
			switch setting.Key {
			case "vcs.revision":
				if info.Commit == "unknown" {
					info.Commit = setting.Value
				}
			case "vcs.time":
				if info.Date == "unknown" {
					info.Date = setting.Value
				}
			}
		}
	}

	return info
}
