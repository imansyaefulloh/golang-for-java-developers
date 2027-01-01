package main

import (
	"errors"
	"net/http"
	"strings"
	"testing"
)

const form = "name=Sari+Dewi&address=Yogyakarta&grams=1200"

// noAnswer lets every request fail.
type noAnswer struct{}

func (noAnswer) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("no answer")
}

func TestCourierIsDown(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	a.visit("POST", "/parcels", form)
	a.visit("GET", "/parcels/RSI123456782", "") // Now the shop knows two events.
	a.client = &http.Client{Transport: noAnswer{}}

	if w := a.visit("POST", "/parcels", form); w.Code != http.StatusBadGateway {
		t.Errorf("a new parcel: status %d, want %d", w.Code, http.StatusBadGateway)
	}
	w := a.visit("GET", "/parcels/RSI123456782", "")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Semarang") {
		t.Errorf("an old parcel: status %d, want the events from before:\n%s", w.Code, w.Body)
	}
}
