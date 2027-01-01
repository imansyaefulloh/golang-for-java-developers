package remind

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// fakeStore keeps orders in memory. Marking the order in broken fails.
type fakeStore struct {
	orders []Order
	err    error
	broken string
}

var errStore = errors.New("the store is broken")

func (s *fakeStore) Orders() ([]Order, error) { return slices.Clone(s.orders), s.err }

func (s *fakeStore) MarkReminded(number string) error {
	if number == s.broken {
		return errStore
	}
	for i := range s.orders {
		if s.orders[i].Number == number {
			s.orders[i].Reminded = true
		}
	}
	return nil
}

// reminded returns the numbers of the orders that are marked.
func (s *fakeStore) reminded() []string {
	var numbers []string
	for _, o := range s.orders {
		if o.Reminded {
			numbers = append(numbers, o.Number)
		}
	}
	return numbers
}

// outbox remembers the texts for each phone. Sending to the phone in broken fails.
type outbox struct {
	sent   map[string][]string
	broken string
}

var errPhone = errors.New("no network")

func (o *outbox) Send(phone, text string) error {
	if phone == o.broken {
		return errPhone
	}
	if o.sent == nil {
		o.sent = map[string][]string{}
	}
	o.sent[phone] = append(o.sent[phone], text)
	return nil
}

func TestAll(t *testing.T) {
	store := &fakeStore{orders: []Order{
		{Number: "RSI1", Phone: "1"},
		{Number: "RSI2", Phone: "2", Paid: true},
		{Number: "RSI3", Phone: "3", Reminded: true},
		{Number: "RSI4", Phone: "4"},
	}}
	var out outbox
	for range 2 { // The second time, there is nothing to do.
		if err := All(store, &out); err != nil {
			t.Fatal(err)
		}
	}
	if len(out.sent) != 2 || len(out.sent["1"]) != 1 || len(out.sent["4"]) != 1 {
		t.Fatalf("sent %v, want one message for 1 and one for 4", out.sent)
	}
	if text := out.sent["4"][0]; !strings.Contains(text, "RSI4") {
		t.Errorf("the text %q doesn't contain the number", text)
	}
	if got, want := store.reminded(), []string{"RSI1", "RSI3", "RSI4"}; !slices.Equal(got, want) {
		t.Errorf("marked %v, want %v", got, want)
	}
}

func TestOneOrderFails(t *testing.T) {
	// The order of the messages isn't promised, so the problems are in the middle.
	store := &fakeStore{broken: "RSI3", orders: []Order{
		{Number: "RSI1", Phone: "1"}, {Number: "RSI2", Phone: "2"}, {Number: "RSI3", Phone: "3"}, {Number: "RSI4", Phone: "4"},
	}}
	out := outbox{broken: "2"}
	err := All(store, &out)
	if !errors.Is(err, errPhone) || !errors.Is(err, errStore) {
		t.Errorf("error %v, want both %v and %v", err, errPhone, errStore)
	}
	if got, want := store.reminded(), []string{"RSI1", "RSI4"}; !slices.Equal(got, want) {
		t.Errorf("marked %v, want %v", got, want)
	}
}

func TestNoOrders(t *testing.T) {
	if err := All(&fakeStore{err: errStore}, &outbox{}); !errors.Is(err, errStore) {
		t.Errorf("error %v, want %v", err, errStore)
	}
}
