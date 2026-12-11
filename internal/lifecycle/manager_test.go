package lifecycle

import (
	"errors"
	"io/fs"
	"slices"
	"testing"
)

func TestManager_ZeroValue(t *testing.T) {
	var manager Manager

	for range 3 {
		if err := manager.Close(); err != nil {
			t.Errorf("empty manager close = %v; want nil", err)
		}
	}
}

func TestManager_ReverseCleanupOrder(t *testing.T) {
	var manager Manager
	var order []int

	for i := 1; i <= 3; i++ {
		err := manager.Register(func() error {
			order = append(order, i)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	if err := manager.Close(); err != nil {
		t.Fatal(err)
	}

	want := []int{3, 2, 1}

	if !slices.Equal(order, want) {
		t.Errorf("cleanup order = %v; want %v", order, want)
	}
}

func TestManager_CompleteCleanupAndErrorAggregation(t *testing.T) {
	var manager Manager
	var order []int

	firstFault := errors.New("first cleanup failed")
	lastFault := errors.New("last cleanup failed")

	faults := []error{
		firstFault,
		nil,
		lastFault,
	}

	for i, fault := range faults {
		err := manager.Register(func() error {
			order = append(order, i)
			return fault
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	err := manager.Close()

	for _, fault := range []error{firstFault, lastFault} {
		if !errors.Is(err, fault) {
			t.Errorf("cleanup error %v is missing %v", err, fault)
		}
	}

	want := []int{2, 1, 0}

	if !slices.Equal(order, want) {
		t.Errorf("cleanup order = %v; want %v", order, want)
	}
}

func TestManager_IdempotentClose(t *testing.T) {
	for _, fault := range []error{
		nil,
		errors.New("cleanup failed"),
	} {
		name := "successful cleanup"
		if fault != nil {
			name = "failed cleanup"
		}

		t.Run(name, func(t *testing.T) {
			var manager Manager
			calls := 0

			err := manager.Register(func() error {
				calls++
				return fault
			})
			if err != nil {
				t.Fatal(err)
			}

			for range 5 {
				if err := manager.Close(); !errors.Is(err, fault) {
					t.Errorf("close = %v; want %v", err, fault)
				}
			}

			if calls != 1 {
				t.Errorf("cleanup calls = %d; want 1", calls)
			}
		})
	}
}

func TestManager_ErrorPersistence(t *testing.T) {
	var manager Manager

	firstFault := errors.New("first cleanup failed")
	secondFault := errors.New("second cleanup failed")

	for _, fault := range []error{firstFault, secondFault} {
		err := manager.Register(func() error {
			return fault
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	first := manager.Close()

	if !errors.Is(first, firstFault) ||
		!errors.Is(first, secondFault) {
		t.Fatalf("incomplete cleanup result: %v", first)
	}

	for range 3 {
		err := manager.Close()

		if !errors.Is(err, first) {
			t.Errorf("close = %v; want stored result %v",
				err, first)
		}
	}
}

func TestManager_RejectNilCleanup(t *testing.T) {
	var manager Manager

	if err := manager.Register(nil); !errors.Is(err, fs.ErrInvalid) {
		t.Errorf("nil registration = %v; want fs.ErrInvalid", err)
	}

	calls := 0

	if err := manager.Register(func() error {
		calls++
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	if err := manager.Close(); err != nil {
		t.Fatal(err)
	}

	if calls != 1 {
		t.Errorf("cleanup calls = %d; want 1", calls)
	}
}

func TestManager_RejectRegistrationAfterClose(t *testing.T) {
	var manager Manager

	if err := manager.Close(); err != nil {
		t.Fatal(err)
	}

	calls := 0

	cleanup := func() error {
		calls++
		return nil
	}

	err := manager.Register(cleanup)

	if !errors.Is(err, fs.ErrClosed) {
		t.Fatalf("registration = %v; want fs.ErrClosed", err)
	}

	if err := manager.Close(); err != nil {
		t.Fatal(err)
	}

	if calls != 0 {
		t.Fatal("manager invoked an unowned cleanup callback")
	}

	// Rejected registration leaves ownership with the caller.
	if err := cleanup(); err != nil {
		t.Fatal(err)
	}

	if calls != 1 {
		t.Errorf("caller cleanup calls = %d; want 1", calls)
	}
}

func TestManager_RejectRegistrationDuringClose(t *testing.T) {
	var manager Manager

	rejectedCalls := 0

	rejected := func() error {
		rejectedCalls++
		return nil
	}

	err := manager.Register(func() error {
		err := manager.Register(rejected)

		if !errors.Is(err, fs.ErrClosed) {
			t.Errorf("registration during close = %v; want fs.ErrClosed",
				err)
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := manager.Close(); err != nil {
		t.Fatal(err)
	}

	if rejectedCalls != 0 {
		t.Fatal("manager acquired a callback during cleanup")
	}
}

func TestManager_IndependentInstances(t *testing.T) {
	var first Manager
	var second Manager

	firstCalls := 0
	secondCalls := 0

	if err := first.Register(func() error {
		firstCalls++
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	if err := second.Register(func() error {
		secondCalls++
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	if firstCalls != 1 || secondCalls != 0 {
		t.Fatal("closing first manager affected second manager")
	}

	if err := second.Close(); err != nil {
		t.Fatal(err)
	}

	if firstCalls != 1 || secondCalls != 1 {
		t.Fatal("unexpected cleanup ownership")
	}
}
