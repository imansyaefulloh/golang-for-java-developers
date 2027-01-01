package courier_test

import (
	"errors"
	"io"
	"net/http"
	"testing"
	"testing/iotest"
	"testing/synctest"

	"example.com/resi/courier"
	"example.com/resi/parcel"
	"github.com/google/go-cmp/cmp"
)

func TestErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		want   error
	}{
		{"wrong key", 401, courier.ErrKey},
		{"unknown parcel", 404, courier.ErrNotFound},
		{"too many requests", 429, courier.ErrBusy},
		{"out of service", 503, courier.ErrUnavailable},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) { // The client waits before it tries again.
				client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
					http.Error(w, `{"error": "something"}`, test.status)
				})
				if _, err := client.Track(t.Context(), "RSI123456782"); !errors.Is(err, test.want) {
					t.Errorf("error %v, want %v", err, test.want)
				}
			})
		})
	}
}

func TestInvalidParcel(t *testing.T) {
	client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		io.WriteString(w, `{"error": "wrong fields", "fields": {"to": "is missing", "grams": "is 0"}}`)
	})
	_, err := client.Create(t.Context(), parcel.Label{})
	invalid, ok := errors.AsType[*courier.InvalidError](err)
	if !ok {
		t.Fatalf("error %v, want an InvalidError", err)
	}
	if diff := cmp.Diff(map[string]string{"to": "is missing", "grams": "is 0"}, invalid.Fields); diff != "" {
		t.Errorf("wrong fields (-want +got):\n%s", diff)
	}
	if got, want := err.Error(), "the courier refused the parcel: grams, to"; got != want {
		t.Errorf("the message is %q, want %q", got, want)
	}
}

// An answer that nobody planned must become an error, and never an empty parcel.
func TestStrangeAnswers(t *testing.T) {
	tests := map[string]http.HandlerFunc{
		"unknown status":     func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusTeapot) },
		"a page, not JSON":   func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "<h1>Welcome</h1>") },
		"nothing":            func(w http.ResponseWriter, r *http.Request) {},
		"422 without fields": func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusUnprocessableEntity) },
		"a lost connection":  func(w http.ResponseWriter, r *http.Request) { panic(http.ErrAbortHandler) },
	}
	for name, handler := range tests {
		t.Run(name, func(t *testing.T) {
			p, err := newClient(t, handler).Track(t.Context(), "RSI123456782")
			if err == nil {
				t.Errorf("no error, but the parcel %+v", p)
			}
		})
	}
}

// transport answers requests without any network.
type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestAnswerBreaksOff(t *testing.T) {
	broken := errors.New("the cable is broken")
	client := courier.New("https://courier.example", "test-key", &http.Client{
		Transport: transport(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(iotest.ErrReader(broken))}, nil
		}),
	})
	if _, err := client.Track(t.Context(), "RSI123456782"); !errors.Is(err, broken) {
		t.Errorf("error %v, want %v", err, broken)
	}
}
