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
	release map[string]chan error // the result of Send, by the text
}

func newSlowSender(texts ...string) *slowSender {
	s := &slowSender{release: map[string]chan error{}}
	for _, text := range texts {
		s.release[text] = make(chan error)
	}
	return s
}

func (s *slowSender) Send(_ context.Context, _, text string) error {
	s.count.Add(1)
	return <-s.release[text]
}

const (
	onTheWay  = "Your parcel RSI123456782: on the way"
	delivered = "Your parcel RSI123456782: delivered"
)

// Two updates at the same moment must not send the same news twice.
func TestUpdateTwiceAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sender := newSlowSender(delivered)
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
		close(sender.release[delivered])
	})
}

// An old message that fails late must not make newer news look untold.
func TestLateFailureKeepsNewerStatus(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sender := newSlowSender(onTheWay, delivered)
		tracker := &stubTracker{status: "on the way"}
		service := notice.New(tracker, sender, at(12, 0))
		update := func() { service.Update(t.Context(), "RSI123456782", "0812") }

		go update()
		synctest.Wait()
		tracker.status = "delivered"
		go update()
		synctest.Wait()
		sender.release[onTheWay] <- errors.New("no network")
		sender.release[delivered] <- nil
		synctest.Wait()

		go update() // Nothing is new.
		synctest.Wait()
		if got := sender.count.Load(); got != 2 {
			t.Errorf("%d messages, want 2", got)
		}
		close(sender.release[delivered])
	})
}
