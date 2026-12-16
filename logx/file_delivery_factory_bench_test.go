package logx_test

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/DaniDeer/go-logx/logx"
)

func openDeliveryBenchmark(
	filename string,
) (*slog.Logger, logx.Cleanup, error) {
	var capacity int

	switch os.Getenv("BENCH_FILE_BUFFER") {
	case "", "0":
		capacity = 0
	case "8192":
		capacity = 8192
	case "16384":
		capacity = 16384
	case "32768":
		capacity = 32768
	case "65536":
		capacity = 65536
	default:
		return nil, nil, fmt.Errorf(
			"unsupported BENCH_FILE_BUFFER value",
		)
	}

	var policy logx.FilePolicy

	switch os.Getenv("BENCH_FILE_MANAGED") {
	case "", "0":
	case "1":
		policy = logx.DefaultFilePolicy()
	default:
		return nil, nil, fmt.Errorf(
			"unsupported BENCH_FILE_MANAGED value",
		)
	}

	policy.Buffer.MaxBytes = capacity
	if capacity == 0 {
		policy.Buffer.MaxDelay = 0
	}

	result, err := logx.New(logx.Config{
		File: &logx.FileConfig{
			Filename: filename,
			Level:    slog.LevelInfo,
			Policy:   &policy,
		},
	})
	if err != nil {
		return nil, nil, err
	}

	return result.Logger, result.Cleanup, nil
}
