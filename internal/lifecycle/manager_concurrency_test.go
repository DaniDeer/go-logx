package lifecycle

import (
	"errors"
	"io/fs"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
)

func TestManager_ConcurrentClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const callers = 16

		var manager Manager

		firstFault := errors.New("first cleanup failed")
		secondFault := errors.New("second cleanup failed")

		entered := make(chan struct{})
		release := make(chan struct{})

		var firstCalls atomic.Int32
		var secondCalls atomic.Int32

		if err := manager.Register(func() error {
			firstCalls.Add(1)
			return firstFault
		}); err != nil {
			t.Fatal(err)
		}

		if err := manager.Register(func() error {
			secondCalls.Add(1)
			close(entered)
			<-release

			return secondFault
		}); err != nil {
			t.Fatal(err)
		}

		results := make(chan error, callers)

		go func() {
			results <- manager.Close()
		}()

		<-entered

		for range callers - 1 {
			go func() {
				results <- manager.Close()
			}()
		}

		// All other goroutines must now be durably blocked.
		synctest.Wait()

		if got := len(results); got != 0 {
			t.Errorf("%d close calls returned before cleanup completed",
				got)
		}

		if got := secondCalls.Load(); got != 1 {
			t.Errorf("second cleanup calls = %d; want 1", got)
		}

		if got := firstCalls.Load(); got != 0 {
			t.Errorf("first cleanup calls = %d; want 0", got)
		}

		close(release)

		var completed error

		for i := range callers {
			err := <-results

			if !errors.Is(err, firstFault) ||
				!errors.Is(err, secondFault) {
				t.Errorf("caller %d received incomplete result: %v",
					i, err)
			}

			if i == 0 {
				completed = err
			} else if !errors.Is(err, completed) {
				t.Errorf("caller %d did not receive stored result", i)
			}
		}

		if got := firstCalls.Load(); got != 1 {
			t.Errorf("first cleanup calls = %d; want 1", got)
		}

		if got := secondCalls.Load(); got != 1 {
			t.Errorf("second cleanup calls = %d; want 1", got)
		}

		if err := manager.Close(); !errors.Is(err, completed) {
			t.Errorf("subsequent close = %v; want stored result", err)
		}
	})
}

func TestManager_ConcurrentRegistrationDuringClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var manager Manager

		entered := make(chan struct{})
		release := make(chan struct{})
		closed := make(chan error, 1)

		if err := manager.Register(func() error {
			close(entered)
			<-release

			return nil
		}); err != nil {
			t.Fatal(err)
		}

		go func() {
			closed <- manager.Close()
		}()

		<-entered

		var rejectedCalls atomic.Int32

		rejected := func() error {
			rejectedCalls.Add(1)
			return nil
		}

		registration := make(chan error, 1)

		go func() {
			registration <- manager.Register(rejected)
		}()

		synctest.Wait()

		select {
		case err := <-registration:
			if !errors.Is(err, fs.ErrClosed) {
				t.Errorf("registration = %v; want fs.ErrClosed", err)
			}
		default:
			t.Error("registration blocked behind active cleanup")
		}

		close(release)

		if err := <-closed; err != nil {
			t.Fatal(err)
		}

		if got := rejectedCalls.Load(); got != 0 {
			t.Errorf("rejected callback calls = %d; want 0", got)
		}
	})
}

func TestManager_ConcurrentRegistration(t *testing.T) {
	const resources = 64

	var manager Manager
	var group sync.WaitGroup

	var calls [resources]atomic.Int32

	start := make(chan struct{})

	for i := range resources {
		group.Go(func() {
			<-start

			err := manager.Register(func() error {
				calls[i].Add(1)
				return nil
			})

			if err != nil {
				t.Errorf("register resource %d: %v", i, err)
			}
		})
	}

	close(start)
	group.Wait()

	if err := manager.Close(); err != nil {
		t.Fatal(err)
	}

	for i := range resources {
		if got := calls[i].Load(); got != 1 {
			t.Errorf("resource %d cleanup calls = %d; want 1", i, got)
		}
	}
}

func TestManager_RegisterCloseRace(t *testing.T) {
	const resources = 64

	var manager Manager
	var group sync.WaitGroup

	var managerCalls [resources]atomic.Int32
	var callerCalls [resources]atomic.Int32

	start := make(chan struct{})

	for i := range resources {
		group.Go(func() {
			<-start

			err := manager.Register(func() error {
				managerCalls[i].Add(1)
				return nil
			})

			switch {
			case err == nil:
				// Ownership transferred to the manager.

			case errors.Is(err, fs.ErrClosed):
				// Ownership remains with the registering caller.
				callerCalls[i].Add(1)

			default:
				t.Errorf("resource %d registration: %v", i, err)
			}
		})
	}

	group.Go(func() {
		<-start

		if err := manager.Close(); err != nil {
			t.Errorf("concurrent close: %v", err)
		}
	})

	close(start)
	group.Wait()

	if err := manager.Close(); err != nil {
		t.Fatal(err)
	}

	for i := range resources {
		owned := managerCalls[i].Load()
		rejected := callerCalls[i].Load()

		if owned+rejected != 1 {
			t.Errorf(
				"resource %d: manager=%d caller=%d; want exactly one owner",
				i, owned, rejected,
			)
		}
	}
}

func TestManager_IndependentConcurrentClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var first Manager
		var second Manager

		entered := make(chan struct{})
		release := make(chan struct{})
		firstResult := make(chan error, 1)
		secondResult := make(chan error, 1)

		if err := first.Register(func() error {
			close(entered)
			<-release

			return nil
		}); err != nil {
			t.Fatal(err)
		}

		var secondCalls atomic.Int32

		if err := second.Register(func() error {
			secondCalls.Add(1)
			return nil
		}); err != nil {
			t.Fatal(err)
		}

		go func() {
			firstResult <- first.Close()
		}()

		<-entered

		go func() {
			secondResult <- second.Close()
		}()

		synctest.Wait()

		select {
		case err := <-secondResult:
			if err != nil {
				t.Errorf("second manager close: %v", err)
			}
		default:
			t.Error("first manager blocked independent cleanup")
		}

		if got := secondCalls.Load(); got != 1 {
			t.Errorf("second cleanup calls = %d; want 1", got)
		}

		if len(firstResult) != 0 {
			t.Error("first manager returned before cleanup completed")
		}

		close(release)

		if err := <-firstResult; err != nil {
			t.Fatal(err)
		}
	})
}
