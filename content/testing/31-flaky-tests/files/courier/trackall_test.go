package courier_test

import (
	"errors"
	"fmt"
	"net/http"
	"path"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"example.com/resi/courier"
)

// slowly answers every request after a second. It doesn't know the parcel RSI4.
func slowly(w http.ResponseWriter, r *http.Request) {
	time.Sleep(time.Second)
	number := path.Base(r.URL.Path)
	if number == "RSI4" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	fmt.Fprintf(w, `{"number": %q, "status": "delivered"}`, number)
}

func TestTrackAll(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := newClient(t, slowly)
		var numbers []string
		for i := range 10 {
			numbers = append(numbers, fmt.Sprintf("RSI%d", i))
		}
		start := time.Now()
		parcels, err := client.TrackAll(t.Context(), numbers)

		// Ten parcels, four at once: 4 + 4 + 2.
		if got, want := time.Since(start), 3*time.Second; got != want {
			t.Errorf("TrackAll took %v, want %v", got, want)
		}
		if !errors.Is(err, courier.ErrNotFound) {
			t.Errorf("error %v, want %v", err, courier.ErrNotFound)
		}
		if len(parcels) != 9 {
			t.Errorf("%d parcels, want 9", len(parcels))
		}
		for number, p := range parcels {
			if p.Number != number {
				t.Errorf("parcels[%q] is the parcel %q", number, p.Number)
			}
		}
	})
}

// The errors are in the order of the numbers, also if the last answer comes first.
func TestTrackAllErrorOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		delays := map[string]time.Duration{"RSI1": 3 * time.Second, "RSI2": 2 * time.Second, "RSI3": time.Second}
		client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(delays[path.Base(r.URL.Path)])
			w.WriteHeader(http.StatusNotFound)
		})
		_, err := client.TrackAll(t.Context(), []string{"RSI1", "RSI2", "RSI3"})
		if err == nil {
			t.Fatal("no error for unknown parcels")
		}
		var order []string
		for line := range strings.Lines(err.Error()) {
			number, _, _ := strings.Cut(line, ":")
			order = append(order, number)
		}
		if got, want := strings.Join(order, " "), "RSI1 RSI2 RSI3"; got != want {
			t.Errorf("the errors are for %s, want %s", got, want)
		}
	})
}
