package notice

import (
	"errors"
	"slices"
	"testing"
)

// stub always gives the same answer.
type stub struct {
	status string
	err    error
}

func (s stub) Status(string) (string, error) {
	return s.status, s.err
}

// outbox remembers what was sent.
type outbox struct{ sent []string }

func (o *outbox) Send(text string) error {
	o.sent = append(o.sent, text)
	return nil
}

func TestTell(t *testing.T) {
	var out outbox
	err := Tell(stub{status: "delivered"}, &out, "RSI1")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"RSI1: delivered"}
	if !slices.Equal(out.sent, want) {
		t.Errorf("sent %q, want %q", out.sent, want)
	}
}

func TestTellWithoutCourier(t *testing.T) {
	var out outbox
	down := errors.New("the courier is down")
	err := Tell(stub{err: down}, &out, "RSI1")
	if !errors.Is(err, down) {
		t.Errorf("error %v, want %v", err, down)
	}
	if len(out.sent) > 0 {
		t.Errorf("sent %q, want nothing", out.sent)
	}
}
