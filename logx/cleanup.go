package logx

import (
	"errors"
	"fmt"
)

func collectCleanupErrors(
	resourceErr error,
	snapshot DiagnosticSnapshot,
) error {
	var errs []error

	if resourceErr != nil {
		errs = append(
			errs,
			fmt.Errorf("resource cleanup: %w", resourceErr),
		)
	}

	errs = appendFailureHistory(
		errs,
		"console delivery",
		snapshot.Console.Delivery,
	)

	errs = appendFailureHistory(
		errs,
		"file delivery",
		snapshot.File.Delivery,
	)

	errs = appendFailureHistory(
		errs,
		"file buffered delivery",
		snapshot.File.BufferedDelivery,
	)

	errs = appendFailureHistory(
		errs,
		"file maintenance",
		snapshot.File.Maintenance,
	)

	return errors.Join(errs...)
}

func appendFailureHistory(
	errs []error,
	domain string,
	history FailureHistory,
) []error {
	if history.Count == 0 {
		return errs
	}

	if history.First != nil {
		errs = append(
			errs,
			fmt.Errorf("%s: first failure: %w", domain, history.First),
		)
	}

	if history.Count > 1 && history.Last != nil {
		errs = append(
			errs,
			fmt.Errorf("%s: last failure: %w", domain, history.Last),
		)
	}

	return errs
}
