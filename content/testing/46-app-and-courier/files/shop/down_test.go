package main

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"example.com/resi/courier"
	"example.com/resi/courier/couriertest"
)

const form = "name=Sari+Dewi&address=Yogyakarta&grams=1200"

func TestCourierIsDown(t *testing.T) {
	t.Parallel()
	a, c := newApp()
	a.visit("POST", "/parcels", form)
	sent, err := a.store.All(t.Context())
	if err != nil || len(sent) != 1 {
		t.Fatalf("the shop has %v, error %v", sent, err)
	}
	path := "/parcels/" + sent[0].Number
	c.Move(sent[0].Number, "Semarang", "on the way")
	a.visit("GET", path, "") // Now the shop knows two events.

	c.Break(courier.ErrUnavailable)
	if w := a.visit("POST", "/parcels", form); w.Code != http.StatusBadGateway {
		t.Errorf("a new parcel: status %d, want %d", w.Code, http.StatusBadGateway)
	}
	w := a.visit("GET", path, "")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Semarang") {
		t.Errorf("an old parcel: status %d, want the events from before:\n%s", w.Code, w.Body)
	}

	c.Break(nil)
	c.Move(sent[0].Number, "Yogyakarta", "delivered")
	if w := a.visit("GET", path, ""); !strings.Contains(w.Body.String(), "delivered") {
		t.Errorf("the courier works again, but the page has no news:\n%s", w.Body)
	}
}

// slowCourier never answers before its caller gives up.
type slowCourier struct {
	*couriertest.Courier
}

func (slowCourier) Track(ctx context.Context, _ string) (courier.Parcel, error) {
	<-ctx.Done()
	return courier.Parcel{}, ctx.Err()
}

func TestCourierIsSlow(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		a := newAppWith(newMemoryStore(), slowCourier{couriertest.New()})
		p := newShipment()
		if err := a.store.Add(t.Context(), p); err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		w := a.visit("GET", "/parcels/"+p.Number, "")
		if took := time.Since(start); w.Code != http.StatusOK || took != 5*time.Second {
			t.Errorf("status %d after %v, want %d after 5s", w.Code, took, http.StatusOK)
		}
	})
}
