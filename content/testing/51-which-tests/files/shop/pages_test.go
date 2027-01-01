package main

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"example.com/resi/courier"
)

func TestPagesEscapeText(t *testing.T) {
	t.Parallel()
	a, _ := newApp()
	const attack = `<script>alert("hi")</script>`
	typed := url.Values{"name": {attack}, "address": {attack}, "grams": {"1200"}}
	if w := a.visit("POST", "/parcels", typed.Encode()); w.Code != http.StatusSeeOther {
		t.Fatalf("status %d:\n%s", w.Code, w.Body)
	}
	sent, err := a.store.All(t.Context())
	if err != nil || len(sent) != 1 {
		t.Fatalf("the shop has %v, error %v", sent, err)
	}
	old := newShipment(func(p *shipment) {
		p.Number = "RSI409173267"
		p.To.Name = attack
		p.Created = monday.AddDate(0, 0, -30) // So it is late.
	})
	if err := a.store.Add(t.Context(), old); err != nil {
		t.Fatal(err)
	}
	typed.Set("grams", attack) // Now the form is wrong, so it comes back.
	for _, test := range []struct{ method, path, form string }{
		{"GET", "/", ""},
		{"GET", "/parcels/" + sent[0].Number, ""},
		{"GET", "/late", ""},
		{"POST", "/parcels", typed.Encode()},
	} {
		page := a.visit(test.method, test.path, test.form).Body.String()
		if strings.Contains(page, "<script>") {
			t.Errorf("%s %s: the page contains the script:\n%s", test.method, test.path, page)
		}
		if !strings.Contains(page, "&lt;script&gt;") {
			t.Errorf("%s %s: the page doesn't show the text:\n%s", test.method, test.path, page)
		}
	}
}

func TestWrongFormComesBack(t *testing.T) {
	t.Parallel()
	typed := url.Values{"name": {"Sari Dewi"}, "address": {"Jalan Kaliurang 5\nYogyakarta"}, "grams": {"heavy"}, "express": {"on"}}
	a, _ := newApp()
	page := a.visit("POST", "/parcels", typed.Encode()).Body.String()
	for _, want := range []string{
		`<p role="alert">The weight must be a number</p>`,
		`name="name" value="Sari Dewi"`,
		">Jalan Kaliurang 5\nYogyakarta</textarea>",
		`name="grams" value="heavy"`,
		`name="express" checked`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page doesn't contain %s", want)
		}
	}
	if t.Failed() {
		t.Log(page)
	}
}

// The times on the pages are those of Bandung, and not of the computer.
func TestPagesShowLocalTime(t *testing.T) {
	t.Parallel()
	a, _ := newApp()
	p := newShipment(func(p *shipment) { p.Created = at(t, "5 Jan 2027 02:40").UTC() }) // In UTC, it is still the 4th.
	news := courier.Parcel{Number: p.Number, Status: "on the way", Events: []courier.Event{{At: p.Created, Place: "Semarang", Status: "on the way"}}}
	if err := errors.Join(a.store.Add(t.Context(), p), a.store.Update(t.Context(), news)); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		"/":                    "<td>5 Jan 2027</td>",
		"/parcels/" + p.Number: "<li>5 Jan 2027 02:40: Semarang, on the way</li>",
	} {
		if page := a.visit("GET", path, "").Body.String(); !strings.Contains(page, want) {
			t.Errorf("%s doesn't contain %s:\n%s", path, want, page)
		}
	}
}
