package courier_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/resi/courier"
	"example.com/resi/parcel"
	"github.com/google/go-cmp/cmp"
)

// newClient returns a client whose requests go to a handler.
func newClient(t *testing.T, handler http.HandlerFunc) *courier.Client {
	t.Helper()
	server := httptest.NewTestServer(t, handler)
	return courier.New("https://courier.example", "test-key", server.Client())
}

// checkRequest reports what is wrong with a request.
func checkRequest(t *testing.T, r *http.Request, method, path string) {
	t.Helper()
	if got, want := r.Method+" "+r.URL.EscapedPath(), method+" "+path; got != want {
		t.Errorf("the request is %s, want %s", got, want)
	}
	if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
		t.Errorf("Authorization is %q, want the key", got)
	}
}

func TestTrack(t *testing.T) {
	client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		checkRequest(t, r, "GET", "/v1/parcels/RSI123456782")
		io.WriteString(w, `{
			"number": "RSI123456782",
			"status": "on the way",
			"events": [
				{"at": "2026-11-02T03:00:00Z", "place": "Bandung", "status": "announced"},
				{"at": "2026-11-02T09:00:00Z", "place": "Bandung", "status": "on the way"}
			]
		}`)
	})

	got, err := client.Track(t.Context(), "RSI123456782")
	if err != nil {
		t.Fatal(err)
	}
	want := courier.Parcel{
		Number: "RSI123456782",
		Status: "on the way",
		Events: []courier.Event{
			{At: time.Date(2026, 11, 2, 3, 0, 0, 0, time.UTC), Place: "Bandung", Status: "announced"},
			{At: time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC), Place: "Bandung", Status: "on the way"},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("wrong parcel (-want +got):\n%s", diff)
	}
}

func TestTrackStrangeNumber(t *testing.T) {
	client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		checkRequest(t, r, "GET", "/v1/parcels/a%2Fb%3Fc")
		io.WriteString(w, "{}")
	})
	if _, err := client.Track(t.Context(), "a/b?c"); err != nil {
		t.Fatal(err)
	}
}

func TestCreate(t *testing.T) {
	client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		checkRequest(t, r, "POST", "/v1/parcels")
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type is %q, want application/json", got)
		}
		var got any
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("the body isn't JSON: %v", err)
		}
		want := map[string]any{
			"from":    map[string]any{"name": "Toko Melati", "lines": []any{"Bandung"}},
			"to":      map[string]any{"name": "Sari Dewi", "lines": []any{"Jalan Kenanga 5", "Yogyakarta"}},
			"grams":   1200.0,
			"express": true,
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("wrong body (-want +got):\n%s", diff)
		}
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, `{"number": "RSI409173267"}`)
	})

	got, err := client.Create(t.Context(), parcel.Label{
		From:    parcel.Address{Name: "Toko Melati", Lines: []string{"Bandung"}},
		To:      parcel.Address{Name: "Sari Dewi", Lines: []string{"Jalan Kenanga 5", "Yogyakarta"}},
		Grams:   1200,
		Express: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := "RSI409173267"; got != want {
		t.Errorf("the number is %q, want %q", got, want)
	}
}
