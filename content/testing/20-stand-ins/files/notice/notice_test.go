package notice_test

import (
	"context"
	"errors"
	"testing"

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
	service := notice.New(stubTracker{status: "on the way"}, &out)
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
	service := notice.New(stubTracker{err: courier.ErrUnavailable}, &out)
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
	service := notice.New(stubTracker{status: "delivered"}, &out)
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
