package courier_test

import (
	"errors"
	"io"
	"net/http"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"example.com/resi/courier"
	"example.com/resi/parcel"
)

// answer is what the courier says to one request.
type answer struct {
	status     int
	retryAfter string
}

// script returns a handler that gives one answer after the other, and a list
// of the seconds at which the requests arrived.
func script(answers ...answer) (http.HandlerFunc, *[]float64) {
	start := time.Now()
	var arrived []float64
	return func(w http.ResponseWriter, r *http.Request) {
		next := answers[len(arrived)]
		arrived = append(arrived, time.Since(start).Seconds())
		if next.retryAfter != "" {
			w.Header().Set("Retry-After", next.retryAfter)
		}
		w.WriteHeader(next.status)
		io.WriteString(w, `{"number": "RSI123456782"}`)
	}, &arrived
}

func TestRetries(t *testing.T) {
	track := func(t *testing.T, c *courier.Client) error {
		_, err := c.Track(t.Context(), "RSI123456782")
		return err
	}
	create := func(t *testing.T, c *courier.Client) error {
		_, err := c.Create(t.Context(), parcel.Label{})
		return err
	}
	tests := []struct {
		name    string
		call    func(*testing.T, *courier.Client) error
		answers []answer
		arrived []float64 // in seconds
		want    error
	}{
		{"waits as long as the courier says", track, []answer{{429, "7"}, {200, ""}}, []float64{0, 7}, nil},
		{"waits longer each time", track, []answer{{503, ""}, {503, ""}, {200, ""}}, []float64{0, 1, 3}, nil},
		{"gives up after three times", track, []answer{{503, ""}, {429, "5"}, {503, ""}}, []float64{0, 1, 6}, courier.ErrUnavailable},
		{"strange time to wait", track, []answer{{429, "-4"}, {429, "soon"}, {200, ""}}, []float64{0, 1, 3}, nil},
		{"the longest time to wait", track, []answer{{429, "30"}, {200, ""}}, []float64{0, 30}, nil},
		{"more time than we have", track, []answer{{429, "31"}}, []float64{0}, courier.ErrBusy},
		{"more time than a Duration has", track, []answer{{429, "10000000000"}}, []float64{0}, courier.ErrBusy},
		{"no second try for other errors", track, []answer{{404, "1"}}, []float64{0}, courier.ErrNotFound},
		{"creates again if the courier was busy", create, []answer{{429, "2"}, {201, ""}}, []float64{0, 2}, nil},
		{"never creates twice", create, []answer{{503, "1"}}, []float64{0}, courier.ErrUnavailable},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				handler, arrived := script(test.answers...)
				err := test.call(t, newClient(t, handler))
				if !errors.Is(err, test.want) {
					t.Errorf("error %v, want %v", err, test.want)
				}
				if !slices.Equal(*arrived, test.arrived) {
					t.Errorf("requests after %v seconds, want %v", *arrived, test.arrived)
				}
			})
		})
	}
}

// The second request must contain the parcel again.
func TestRetrySendsBodyAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var bodies []string
		client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Error(err)
			}
			bodies = append(bodies, string(body))
			if len(bodies) == 1 {
				w.WriteHeader(http.StatusTooManyRequests)
				return
			}
			io.WriteString(w, `{"number": "RSI123456782"}`)
		})
		if _, err := client.Create(t.Context(), parcel.Label{Grams: 1200}); err != nil {
			t.Fatal(err)
		}
		if len(bodies) != 2 || bodies[0] == "" || bodies[0] != bodies[1] {
			t.Errorf("the bodies are %q, want the same twice", bodies)
		}
	})
}
