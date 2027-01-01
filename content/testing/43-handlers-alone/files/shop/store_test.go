package main

import (
	"errors"
	"testing"
	"time"

	"example.com/resi/courier"
	"example.com/resi/parcel"
	"github.com/google/go-cmp/cmp"
)

func newStore(t *testing.T) *store {
	t.Helper()
	s, err := openStore(t.Context(), testDatabase(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

// monday is 4 January 2027 at 9:00 in Bandung.
var monday = time.Date(2027, 1, 4, 2, 0, 0, 0, time.UTC)

// newShipment returns a good shipment. A test changes only what matters to it.
func newShipment(changes ...func(*shipment)) shipment {
	p := shipment{
		Number:  "RSI123456782",
		To:      parcel.Address{Name: "Sari Dewi", Lines: []string{"Jalan Kaliurang 5", "Yogyakarta"}},
		Grams:   1200,
		Status:  "announced",
		Created: monday,
	}
	for _, change := range changes {
		change(&p)
	}
	return p
}

func TestStorage(t *testing.T) {
	t.Parallel()
	t.Run("PostgreSQL", func(t *testing.T) {
		t.Parallel()
		testStorage(t, func(t *testing.T) storage { return newStore(t) })
	})
	t.Run("memory", func(t *testing.T) {
		t.Parallel()
		testStorage(t, func(*testing.T) storage { return newMemoryStore() })
	})
}

// testStorage checks what every storage must do. empty returns a new one.
func testStorage(t *testing.T, empty func(*testing.T) storage) {
	t.Run("keeps everything", func(t *testing.T) {
		t.Parallel()
		s := empty(t)
		want := newShipment(func(p *shipment) { p.Express = true })
		if err := s.Add(t.Context(), want); err != nil {
			t.Fatal(err)
		}
		got, err := s.Find(t.Context(), want.Number)
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("wrong shipment (-want +got):\n%s", diff)
		}
		if _, err := s.Find(t.Context(), "RSI999999998"); !errors.Is(err, errUnknown) {
			t.Errorf("an unknown parcel: error %v, want %v", err, errUnknown)
		}
	})

	t.Run("has each number once", func(t *testing.T) {
		t.Parallel()
		s := empty(t)
		if err := s.Add(t.Context(), newShipment()); err != nil {
			t.Fatal(err)
		}
		if err := s.Add(t.Context(), newShipment()); err == nil {
			t.Error("no error for the same number again")
		}
	})

	t.Run("sorts its lists", func(t *testing.T) {
		t.Parallel()
		s := empty(t)
		for _, p := range []shipment{
			{Number: "middle", Created: monday.Add(time.Hour), Status: "delivered"},
			{Number: "oldest", Created: monday, Status: "announced"},
			{Number: "newest", Created: monday.Add(2 * time.Hour), Status: "on the way"},
		} {
			if err := s.Add(t.Context(), p); err != nil {
				t.Fatal(err)
			}
		}
		all, err := s.All(t.Context())
		if diff := cmp.Diff([]string{"newest", "middle", "oldest"}, numbers(all)); err != nil || diff != "" {
			t.Errorf("All: error %v, (-want +got):\n%s", err, diff)
		}
		undelivered, err := s.Undelivered(t.Context())
		if diff := cmp.Diff([]string{"oldest", "newest"}, numbers(undelivered)); err != nil || diff != "" {
			t.Errorf("Undelivered: error %v, (-want +got):\n%s", err, diff)
		}
	})

	t.Run("learns from the courier", func(t *testing.T) {
		t.Parallel()
		s := empty(t)
		if err := s.Add(t.Context(), newShipment()); err != nil {
			t.Fatal(err)
		}
		announced := courier.Event{At: monday, Place: "Bandung", Status: "announced"}
		onTheWay := courier.Event{At: monday.Add(17 * time.Hour), Place: "Semarang", Status: "on the way"}
		news := courier.Parcel{Number: "RSI123456782", Status: "on the way", Events: []courier.Event{announced, onTheWay}}

		sameTimes := news // 2:00 in UTC and 9:00 in Bandung are the same moment.
		sameTimes.Events = []courier.Event{announced, onTheWay}
		sameTimes.Events[0].At = announced.At.In(time.FixedZone("WIB", 7*60*60))

		for visit, news := range []courier.Parcel{news, news, sameTimes} { // The courier sends all events each time.
			if err := s.Update(t.Context(), news); err != nil {
				t.Fatal(err)
			}
			events, err := s.Events(t.Context(), news.Number)
			if diff := cmp.Diff(news.Events, events); err != nil || diff != "" {
				t.Errorf("visit %d: error %v, wrong events (-want +got):\n%s", visit, err, diff)
			}
		}
		p, err := s.Find(t.Context(), news.Number)
		if err != nil || p.Status != news.Status {
			t.Errorf("status %q, error %v, want %q", p.Status, err, news.Status)
		}

		news.Number = "RSI999999998"
		if err := s.Update(t.Context(), news); !errors.Is(err, errUnknown) {
			t.Errorf("an unknown parcel: error %v, want %v", err, errUnknown)
		}
	})
}

func numbers(list []shipment) []string {
	var all []string
	for _, p := range list {
		all = append(all, p.Number)
	}
	return all
}

// The database of the real shop has events twice, from the time before the rule.
func TestSchemaRepairsOldData(t *testing.T) {
	t.Parallel()
	address := testDatabase(t)
	execute(t, address, schema+`;
		DROP INDEX events_once;
		INSERT INTO parcels VALUES ('RSI123456782', 'Sari', 'Solo', 1200, false, 'announced', '2027-01-04T02:00:00Z');
		INSERT INTO events VALUES ('RSI123456782', '2027-01-04T02:00:00Z', 'Bandung', 'announced');
		INSERT INTO events VALUES ('RSI123456782', '2027-01-04T02:00:00Z', 'Bandung', 'announced');
		INSERT INTO events VALUES ('RSI123456782', '2027-01-04T19:00:00Z', 'Semarang', 'on the way')`)
	s, err := openStore(t.Context(), address)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	events, err := s.Events(t.Context(), "RSI123456782")
	if err != nil || len(events) != 2 {
		t.Errorf("%d events, error %v, want 2", len(events), err)
	}
}
