// Package main demonstrates collecting independent failures and logging
// them once as a structured error tree.
package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/DaniDeer/go-logx/errx"
	"github.com/DaniDeer/go-logx/logx"
)

type order struct {
	id     string
	amount int
}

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

	processBatch(logger, []order{
		{id: "order-1", amount: 1500},
		{id: "order-2", amount: -100},
		{id: "order-3", amount: 2500},
		{id: "order-4", amount: 0},
	})

	return 0
}

func processBatch(logger *slog.Logger, orders []order) {
	var failures []error

	for _, item := range orders {
		if err := processOrder(item); err != nil {
			failures = append(failures, err)
		}
	}

	// Join preserves independent error branches and returns nil
	// when there are no failures.
	if err := errx.Join(failures...); err != nil {
		// Shared attributes describe the operation, not individual branches.
		err = errx.With(err, "batch_id", "batch-42")

		logger.Error("batch completed with failures",
			slog.Any("error", err),
			slog.Int("total", len(orders)),
			slog.Int("failed", len(failures)),
			slog.Int("succeeded", len(orders)-len(failures)),
		)
		return
	}

	logger.Info("batch completed",
		slog.Int("total", len(orders)),
	)
}

func processOrder(item order) error {
	if item.amount <= 0 {
		return errx.New("invalid order amount",
			"order_id", item.id,
			"amount_cents", item.amount,
		)
	}

	return nil
}
