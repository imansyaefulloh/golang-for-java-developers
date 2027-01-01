package together

import (
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
)

func TestSameKey(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var g Group
		var calls atomic.Int32
		broken := errors.New("no answer")
		release := make(chan struct{})
		do := func() {
			value, err := g.Do("a", func() (string, error) {
				calls.Add(1)
				<-release
				return "x", broken
			})
			if value != "x" || !errors.Is(err, broken) {
				t.Errorf("Do = %q, %v, want x and the error", value, err)
			}
		}

		go do()
		synctest.Wait() // The function is running.
		go do()
		synctest.Wait() // The second goroutine waits for it.
		if got := calls.Load(); got != 1 {
			t.Errorf("the function runs %d times at once, want 1", got)
		}
		close(release)
		synctest.Wait()

		do() // Everything has ended, so it runs again.
		if got := calls.Load(); got != 2 {
			t.Errorf("the function ran %d times, want 2", got)
		}
	})
}

func TestDifferentKeys(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var g Group
		release := make(chan struct{})
		go g.Do("slow", func() (string, error) {
			<-release
			return "slow", nil
		})
		synctest.Wait()

		finished := false
		go func() {
			if value, _ := g.Do("fast", func() (string, error) { return "fast", nil }); value != "fast" {
				t.Errorf("Do = %q, want fast", value)
			}
			finished = true
		}()
		synctest.Wait()
		if !finished {
			t.Error("the fast function waits for the slow one")
		}
		close(release)
	})
}
