// Package main demonstrates integration with github.com/pkg/errors.
//
// errx recognizes and normalizes compatible external stack traces,
// including the stack representation used by pkg/errors.
//
// The presence of a StackTrace method alone does not guarantee
// that its returned representation can be normalized.
package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/DaniDeer/go-logx/errx"
	"github.com/DaniDeer/go-logx/logx"
	pkgerrors "github.com/pkg/errors"
)

func main() {
	os.Exit(execute())
}

func execute() (status int) {
	result, err := logx.New(logx.Config{
		Console: &logx.ConsoleConfig{JSON: true},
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

	if err := fetchUser("user-42"); err != nil {
		logger.Error("request failed", slog.Any("error", err))
	}

	return 0
}

func fetchUser(id string) error {
	if err := queryDB(); err != nil {
		// Enrich the external error without replacing its usable stack.
		return errx.Wrap(err, "fetch user failed", "user_id", id)
	}

	return nil
}

func queryDB() error {
	return pkgerrors.New("connection refused")
}
