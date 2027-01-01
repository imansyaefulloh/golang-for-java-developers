package main

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestPagesEscapeText(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	const attack = `<script>alert("hi")</script>`
	typed := url.Values{"name": {attack}, "address": {attack}, "grams": {"1200"}}
	if w := a.visit("POST", "/parcels", typed.Encode()); w.Code != http.StatusSeeOther {
		t.Fatalf("status %d:\n%s", w.Code, w.Body)
	}
	old := newShipment(func(p *shipment) {
		p.Number = "RSI409173267"
		p.To.Name = attack
		p.Created = time.Now().AddDate(0, 0, -30) // So it is late.
	})
	if err := a.store.Add(t.Context(), old); err != nil {
		t.Fatal(err)
	}
	typed.Set("grams", attack) // Now the form is wrong, so it comes back.
	for _, test := range []struct{ method, path, form string }{
		{"GET", "/", ""},
		{"GET", "/parcels/RSI123456782", ""},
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
	page := newApp(t).visit("POST", "/parcels", typed.Encode()).Body.String()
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
