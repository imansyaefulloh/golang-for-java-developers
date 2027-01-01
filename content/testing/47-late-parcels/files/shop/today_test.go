package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"example.com/resi/courier"
	"example.com/resi/parcel"
	"github.com/google/go-cmp/cmp"
)

var update = flag.Bool("update", false, "write the golden files")

// TestToday writes down what the shop answers to a visitor, right or wrong.
func TestToday(t *testing.T) {
	t.Parallel()
	server := httptest.NewTestServer(t, http.HandlerFunc(sameAnswer))
	a := newAppWith(newStore(t), courier.New("https://courier.example", "test-key", server.Client()))
	err := a.store.Add(t.Context(), shipment{
		Number: "RSI409173267", To: parcel.Address{Name: "Budi", Lines: []string{"Solo"}},
		Grams: 300, Status: "announced", Created: monday.AddDate(0, 0, -30),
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
		fmt.Fprintf(&got, "=== %s %s %s\n%d %s\n%s\n", request.method, request.path, request.form, w.Code, w.Header().Get("Location"), w.Body)
	}
	golden(t, "testdata/today.txt", got.String())
}

// sameAnswer is a courier that always says the same.
func sameAnswer(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, `{"number": "RSI123456782"}`)
		return
	}
	io.WriteString(w, `{"number": "RSI123456782", "status": "on the way", "events": [
		{"at": "2027-01-04T02:15:00Z", "place": "Bandung", "status": "announced"},
		{"at": "2027-01-04T19:40:00Z", "place": "Semarang", "status": "on the way"}
	]}`)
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
