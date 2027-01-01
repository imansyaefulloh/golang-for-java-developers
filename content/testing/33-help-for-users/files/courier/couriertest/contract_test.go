package couriertest_test

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"os"
	"slices"
	"testing"

	"example.com/resi/courier"
	"example.com/resi/courier/couriertest"
	"example.com/resi/parcel"
	"github.com/google/go-cmp/cmp"
)

// api is what the fake and the client have in common.
type api interface {
	Create(context.Context, parcel.Label) (string, error)
	Track(context.Context, string) (courier.Parcel, error)
}

func TestFakeCourier(t *testing.T) { testCourier(t, couriertest.New()) }

// The client and the fake together are a courier, too.
func TestClientOfFakeCourier(t *testing.T) {
	testCourier(t, couriertest.NewClient(t, couriertest.New()))
}

func TestRealCourier(t *testing.T) {
	address := os.Getenv("COURIER_URL")
	if address == "" {
		t.Skip("COURIER_URL is the address of a courier for this test")
	}
	testCourier(t, courier.New(address, os.Getenv("COURIER_KEY"), http.DefaultClient))
}

// good is a label that every courier accepts.
var good = parcel.Label{
	From:  parcel.Address{Name: "Toko Melati", Lines: []string{"Jalan Merdeka 10", "Bandung"}},
	To:    parcel.Address{Name: "Sari Dewi", Lines: []string{"Yogyakarta"}},
	Grams: 1200,
}

// testCourier checks what every courier must do.
func testCourier(t *testing.T, c api) {
	t.Run("a new parcel is announced", func(t *testing.T) {
		t.Parallel()
		number, err := c.Create(t.Context(), good)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := parcel.Parse(number); err != nil {
			t.Errorf("the number %q is wrong: %v", number, err)
		}
		p, err := c.Track(t.Context(), number)
		if err != nil {
			t.Fatal(err)
		}
		if len(p.Events) != 1 || p.Events[0].At.IsZero() {
			t.Fatalf("the events are %+v, want one with a time", p.Events)
		}
		want := courier.Parcel{
			Number: number,
			Status: "announced",
			Events: []courier.Event{{At: p.Events[0].At, Place: "Bandung", Status: "announced"}},
		}
		if diff := cmp.Diff(want, p); diff != "" {
			t.Errorf("wrong parcel (-want +got):\n%s", diff)
		}
	})

	t.Run("an answer belongs to the caller", func(t *testing.T) {
		t.Parallel()
		number, err := c.Create(t.Context(), good)
		if err != nil {
			t.Fatal(err)
		}
		p, err := c.Track(t.Context(), number)
		if err != nil {
			t.Fatal(err)
		}
		p.Events[0].Place = "changed"
		if p, err = c.Track(t.Context(), number); err != nil || p.Events[0].Place != "Bandung" {
			t.Errorf("after a change of the last answer: %+v, error %v, want Bandung", p.Events, err)
		}
	})

	t.Run("each parcel has its own number", func(t *testing.T) {
		t.Parallel()
		first, err1 := c.Create(t.Context(), good)
		second, err2 := c.Create(t.Context(), good)
		if err := errors.Join(err1, err2); err != nil {
			t.Fatal(err)
		}
		if first == second {
			t.Errorf("two parcels have the number %s", first)
		}
	})

	t.Run("an unknown parcel", func(t *testing.T) {
		t.Parallel()
		if _, err := c.Track(t.Context(), "RSI999999998"); !errors.Is(err, courier.ErrNotFound) {
			t.Errorf("error %v, want %v", err, courier.ErrNotFound)
		}
	})

	t.Run("wrong fields", func(t *testing.T) {
		t.Parallel()
		tooHeavy := good
		tooHeavy.Grams = 30_001
		noSender := good
		noSender.From.Name = ""
		noStreet := good
		noStreet.To.Lines = nil
		for _, test := range []struct {
			label parcel.Label
			want  []string
		}{
			{tooHeavy, []string{"grams"}},
			{noSender, []string{"from"}},
			{noStreet, []string{"to"}},
			{parcel.Label{}, []string{"from", "grams", "to"}},
		} {
			_, err := c.Create(t.Context(), test.label)
			invalid, ok := errors.AsType[*courier.InvalidError](err)
			if !ok {
				t.Errorf("error %v, want an InvalidError for %v", err, test.want)
				continue
			}
			if got := slices.Sorted(maps.Keys(invalid.Fields)); !slices.Equal(got, test.want) {
				t.Errorf("the wrong fields are %v, want %v", got, test.want)
			}
		}
	})
}
