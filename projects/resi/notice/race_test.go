package notice_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"example.com/resi/notice"
)

// slowSender counts messages. Each one waits until the test lets it go.
type slowSender struct {
	count   atomic.Int32
	release chan error // the result of Send
}

func (s *slowSender) Send(context.Context, string, string) error {
	s.count.Add(1)
	return <-s.release
}

// Two updates at the same moment must not send the same news twice.
func TestUpdateTwiceAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sender := &slowSender{release: make(chan error)}
		service := notice.New(stubTracker{status: "delivered"}, sender, at(12, 0))
		update := func() {
			if err := service.Update(t.Context(), "RSI123456782", "0812"); err != nil {
				t.Error(err)
			}
		}

		go update()
		synctest.Wait() // The first update is now in the middle of Send.
		go update()
		synctest.Wait() // The second one is there too, or has nothing to do.

		if got := sender.count.Load(); got != 1 {
			t.Errorf("%d messages, want 1", got)
		}
		close(sender.release)
	})
}

// An old message that fails late must not make newer news look untold.
func TestLateFailureKeepsNewerStatus(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sender := &slowSender{release: make(chan error)}
		tracker := &stubTracker{status: "on the way"}
		service := notice.New(tracker, sender, at(12, 0))
		update := func() { service.Update(t.Context(), "RSI123456782", "0812") }

		go update() // on the way
		synctest.Wait()
		tracker.status = "delivered"
		go update() // delivered
		synctest.Wait()
		sender.release <- errors.New("no network") // for the first message
		sender.release <- nil
		synctest.Wait()

		go update() // Nothing is new.
		synctest.Wait()
		if got := sender.count.Load(); got != 2 {
			t.Errorf("%d messages, want 2", got)
		}
		close(sender.release)
	})
}
