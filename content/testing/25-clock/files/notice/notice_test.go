package notice_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/resi/courier"
	"example.com/resi/notice"
	"github.com/google/go-cmp/cmp"
)

// stubTracker always gives the same answer.
type stubTracker struct {
	status string
	err    error
}

func (s stubTracker) Track(_ context.Context, number string) (courier.Parcel, error) {
	return courier.Parcel{Number: number, Status: s.status}, s.err
}

// at returns a clock that always shows the same time in Bandung.
func at(hour, minute int) func() time.Time {
	zone := time.FixedZone("", 7*60*60)
	return func() time.Time { return time.Date(2027, 1, 1, hour, minute, 0, 0, zone) }
}

type message struct{ Phone, Text string }

// outbox remembers what was sent, and can fail.
type outbox struct {
	sent []message
	err  error
}

func (o *outbox) Send(_ context.Context, phone, text string) error {
	if o.err != nil {
		return o.err
	}
	o.sent = append(o.sent, message{phone, text})
	return nil
}

func TestUpdateSendsNewsOnce(t *testing.T) {
	var out outbox
	service := notice.New(stubTracker{status: "on the way"}, &out, at(12, 0))
	for range 2 {
		if err := service.Update(t.Context(), "RSI123456782", "0812"); err != nil {
			t.Fatal(err)
		}
	}
	want := []message{{"0812", "Your parcel RSI123456782: on the way"}}
	if diff := cmp.Diff(want, out.sent); diff != "" {
		t.Errorf("wrong messages (-want +got):\n%s", diff)
	}
}

func TestUpdateWithoutCourier(t *testing.T) {
	var out outbox
	service := notice.New(stubTracker{err: courier.ErrUnavailable}, &out, at(12, 0))
	if err := service.Update(t.Context(), "RSI123456782", "0812"); !errors.Is(err, courier.ErrUnavailable) {
		t.Errorf("error %v, want %v", err, courier.ErrUnavailable)
	}
	if len(out.sent) > 0 {
		t.Errorf("sent %v, want nothing", out.sent)
	}
}

// A message that wasn't sent must be sent the next time.
func TestUpdateTriesFailedMessageAgain(t *testing.T) {
	broken := errors.New("no network")
	out := outbox{err: broken}
	service := notice.New(stubTracker{status: "delivered"}, &out, at(12, 0))
	if err := service.Update(t.Context(), "RSI123456782", "0812"); !errors.Is(err, broken) {
		t.Errorf("error %v, want %v", err, broken)
	}
	out.err = nil
	if err := service.Update(t.Context(), "RSI123456782", "0812"); err != nil {
		t.Fatal(err)
	}
	if len(out.sent) != 1 {
		t.Errorf("sent %v, want one message", out.sent)
	}
}

func TestUpdateIsQuietAtNight(t *testing.T) {
	tests := []struct {
		name string
		now  func() time.Time
		want int
	}{
		{"before the night", at(20, 59), 1},
		{"the night begins", at(21, 0), 0},
		{"midnight", at(0, 0), 0},
		{"before the morning", at(6, 59), 0},
		{"the morning begins", at(7, 0), 1},
		{"on a server in UTC", func() time.Time { return at(22, 0)().UTC() }, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var out outbox
			service := notice.New(stubTracker{status: "delivered"}, &out, test.now)
			if err := service.Update(t.Context(), "RSI123456782", "0812"); err != nil {
				t.Fatal(err)
			}
			if len(out.sent) != test.want {
				t.Errorf("sent %v, want %d messages", out.sent, test.want)
			}
		})
	}
}

func TestUpdateTellsInTheMorning(t *testing.T) {
	var out outbox
	now := at(23, 0)()
	service := notice.New(stubTracker{status: "delivered"}, &out, func() time.Time { return now })
	for _, want := range []int{0, 1} {
		if err := service.Update(t.Context(), "RSI123456782", "0812"); err != nil {
			t.Fatal(err)
		}
		if len(out.sent) != want {
			t.Errorf("at %v: sent %v, want %d messages", now, out.sent, want)
		}
		now = now.Add(9 * time.Hour)
	}
}
