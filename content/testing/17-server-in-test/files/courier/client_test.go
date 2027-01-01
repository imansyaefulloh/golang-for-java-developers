package courier_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/resi/courier"
	"github.com/google/go-cmp/cmp"
)

func TestTrack(t *testing.T) {
	server := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{
			"number": "RSI123456782",
			"status": "on the way",
			"events": [
				{"at": "2026-11-02T03:00:00Z", "place": "Bandung", "status": "announced"},
				{"at": "2026-11-02T09:00:00Z", "place": "Bandung", "status": "on the way"}
			]
		}`)
	}))
	client := courier.New("https://courier.example", server.Client())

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
