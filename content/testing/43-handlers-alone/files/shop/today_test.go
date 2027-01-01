package main

import (
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"example.com/resi/parcel"
	"github.com/google/go-cmp/cmp"
)

var update = flag.Bool("update", false, "write the golden files")

// day matches the days in the list, because they are different each time.
var day = regexp.MustCompile(`\d+ \w+ \d+</td>`)

// The pages show times in the zone of the computer, so all tests use the same zone.
func TestMain(m *testing.M) {
	time.Local = time.UTC
	m.Run()
}

// TestToday writes down what the shop answers to a visitor, right or wrong.
func TestToday(t *testing.T) {
	t.Parallel()
	a := newAppWith(t, newStore(t))
	err := a.store.Add(t.Context(), shipment{
		Number: "RSI409173267", To: parcel.Address{Name: "Budi", Lines: []string{"Solo"}},
		Grams: 300, Status: "announced", Created: time.Now().AddDate(0, 0, -30),
	})
	if err != nil {
		t.Fatal(err)
	}

	var got strings.Builder
	for _, request := range []struct{ method, path, form string }{
		{"GET", "/", ""},
		{"POST", "/parcels", "name=Sari+Dewi&address=Jalan+Kaliurang+5%0AYogyakarta&grams=1200&express=on"},
		{"POST", "/parcels", "name=Sari+Dewi&grams=1200"},
		{"POST", "/parcels", "name=Sari+Dewi&address=Yogyakarta&grams=heavy"},
		{"GET", "/", ""},
		{"GET", "/parcels/RSI123456782", ""},
		{"GET", "/parcels/RSI123456782", ""},
		{"GET", "/parcels/RSI999999998", ""},
		{"GET", "/late", ""},
	} {
		w := a.visit(request.method, request.path, request.form)
		page := day.ReplaceAllString(w.Body.String(), "SOME DAY</td>")
		fmt.Fprintf(&got, "=== %s %s %s\n%d %s\n%s\n", request.method, request.path, request.form, w.Code, w.Header().Get("Location"), page)
	}
	golden(t, "testdata/today.txt", got.String())
}

// golden compares a text with a file, or writes the file with -update.
func golden(t *testing.T, path, got string) {
	t.Helper()
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(string(want), got); diff != "" {
		t.Errorf("%s is different (-want +got):\n%s", path, diff)
	}
}
