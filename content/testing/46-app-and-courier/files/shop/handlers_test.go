package main

import (
	"net/http"
	"strings"
	"testing"
)

func TestCreateRefuses(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct{ form, want string }{
		"no name":      {"address=Yogyakarta&grams=1200", "A name and an address are needed"},
		"no address":   {"name=Sari&grams=1200", "A name and an address are needed"},
		"only spaces":  {"name=Sari&address=+%0A+&grams=1200", "A name and an address are needed"},
		"no weight":    {"name=Sari&address=Yogyakarta", "The weight must be a number"},
		"wrong weight": {"name=Sari&address=Yogyakarta&grams=1.2kg", "The weight must be a number"},
		"too heavy":    {"name=Sari&address=Yogyakarta&grams=30001", "The courier refuses the parcel: grams must be between 1 and 30000"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, _ := newApp()
			w := a.visit("POST", "/parcels", test.form)
			if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), test.want) {
				t.Errorf("status %d, want %d and %q:\n%s", w.Code, http.StatusBadRequest, test.want, w.Body)
			}
			if list, err := a.store.All(t.Context()); err != nil || len(list) != 0 {
				t.Errorf("the shop saved %v, error %v", list, err)
			}
		})
	}
}

func TestCreateSaves(t *testing.T) {
	t.Parallel()
	a, _ := newApp()
	w := a.visit("POST", "/parcels", "name=+Sari+Dewi+&address=Jalan+Kaliurang+5%0D%0AYogyakarta&grams=1200&express=on")
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/" {
		t.Errorf("status %d, to %q, want %d to /", w.Code, w.Header().Get("Location"), http.StatusSeeOther)
	}
	list, err := a.store.All(t.Context())
	if err != nil || len(list) != 1 {
		t.Fatalf("the shop saved %v, error %v, want one parcel", list, err)
	}
	p := list[0]
	if p.To.Name != "Sari Dewi" || strings.Join(p.To.Lines, "|") != "Jalan Kaliurang 5|Yogyakarta" || p.Grams != 1200 || !p.Express {
		t.Errorf("the shop saved %+v", p)
	}
}

func TestUnknownParcel(t *testing.T) {
	t.Parallel()
	a, _ := newApp()
	for _, test := range []struct{ method, path string }{
		{"GET", "/parcels/RSI999999998"},
		{"POST", "/parcels/RSI999999998/print"},
		{"GET", "/prices"},
	} {
		if w := a.visit(test.method, test.path, ""); w.Code != http.StatusNotFound {
			t.Errorf("%s %s: status %d, want %d", test.method, test.path, w.Code, http.StatusNotFound)
		}
	}
}

func TestDescribe(t *testing.T) {
	t.Parallel()
	fields := map[string]string{"to": "is wrong", "grams": "is too much", "from": "is wrong", "express": "is late", "a": "is new"}
	want := "a is new, express is late, from is wrong, grams is too much, to is wrong"
	if got := describe(fields); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
