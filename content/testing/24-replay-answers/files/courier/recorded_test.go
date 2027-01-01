package courier_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/resi/courier"
	"example.com/resi/parcel"
	"github.com/google/go-cmp/cmp"
)

var record = flag.Bool("record", false, "save the answers of the courier at COURIER_URL")

const recording = "testdata/recorded/answers.json"

// exchange is a request with its answer.
type exchange struct {
	Request  string // method and path
	Sent     string
	Status   int
	Header   http.Header
	Received json.RawMessage // The courier answers only with JSON.
}

// recorder sends requests to the network, and remembers the answers.
type recorder struct{ exchanges []exchange }

func (r *recorder) RoundTrip(request *http.Request) (*http.Response, error) {
	sent, err := readBody(request.Body)
	if err != nil {
		return nil, err
	}
	again := request.Clone(request.Context())
	again.Body = io.NopCloser(bytes.NewReader(sent))
	response, err := http.DefaultTransport.RoundTrip(again)
	if err != nil {
		return nil, err
	}
	received, err := readBody(response.Body)
	if err != nil {
		return nil, err
	}
	r.exchanges = append(r.exchanges, exchange{
		Request:  request.Method + " " + request.URL.RequestURI(),
		Sent:     string(sent),
		Status:   response.StatusCode,
		Header:   safe(response.Header),
		Received: received,
	})
	response.Body = io.NopCloser(bytes.NewReader(received)) // The client wants to read it, too.
	return response, nil
}

// safe returns the headers that a test needs. All others may be secret.
func safe(header http.Header) http.Header {
	kept := http.Header{}
	for _, name := range []string{"Content-Type", "Retry-After"} {
		if value := header.Get(name); value != "" {
			kept.Set(name, value)
		}
	}
	return kept
}

func readBody(body io.ReadCloser) ([]byte, error) {
	if body == nil {
		return nil, nil
	}
	defer body.Close()
	return io.ReadAll(body)
}

func (r *recorder) save(t *testing.T) {
	t.Helper()
	content, err := json.MarshalIndent(r.exchanges, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(recording, append(content, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

// player gives the saved answers, in the same order and for the same requests.
type player struct{ exchanges []exchange }

func (p *player) RoundTrip(request *http.Request) (*http.Response, error) {
	sent, err := readBody(request.Body)
	if err != nil {
		return nil, err
	}
	got := request.Method + " " + request.URL.RequestURI()
	if len(p.exchanges) == 0 {
		return nil, fmt.Errorf("no answer is recorded for %s", got)
	}
	next := p.exchanges[0]
	if got != next.Request || string(sent) != next.Sent {
		return nil, fmt.Errorf("the request is %s with %q, but %s with %q is recorded", got, sent, next.Request, next.Sent)
	}
	p.exchanges = p.exchanges[1:]
	return &http.Response{
		StatusCode: next.Status,
		Header:     next.Header,
		Body:       io.NopCloser(bytes.NewReader(next.Received)),
	}, nil
}

// recordedClient returns a client that gets the saved answers.
// With -record, it asks the real courier and saves the answers.
func recordedClient(t *testing.T) *courier.Client {
	t.Helper()
	if *record {
		var r recorder
		t.Cleanup(func() {
			if !t.Failed() {
				r.save(t)
			}
		})
		return courier.New(os.Getenv("COURIER_URL"), os.Getenv("COURIER_KEY"), &http.Client{Transport: &r})
	}
	content, err := os.ReadFile(recording)
	if err != nil {
		t.Fatal(err)
	}
	var p player
	if err := json.Unmarshal(content, &p.exchanges); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if len(p.exchanges) > 0 && !t.Failed() {
			t.Errorf("%d recorded answers were not used", len(p.exchanges))
		}
	})
	return courier.New("https://courier.example", "test-key", &http.Client{Transport: &p})
}

func TestRecordedAnswers(t *testing.T) {
	client := recordedClient(t)

	got, err := client.Track(t.Context(), "RSI409173267")
	if err != nil {
		t.Fatal(err)
	}
	want := courier.Parcel{
		Number: "RSI409173267",
		Status: "on the way",
		Events: []courier.Event{
			{At: time.Date(2026, 11, 3, 1, 0, 0, 0, time.UTC), Place: "Bandung", Status: "announced"},
			{At: time.Date(2026, 11, 3, 8, 0, 0, 0, time.UTC), Place: "Bandung", Status: "on the way"},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("wrong parcel (-want +got):\n%s", diff)
	}

	if _, err := client.Track(t.Context(), "RSI999999998"); !errors.Is(err, courier.ErrNotFound) {
		t.Errorf("error %v, want %v", err, courier.ErrNotFound)
	}

	_, err = client.Create(t.Context(), parcel.Label{})
	invalid, ok := errors.AsType[*courier.InvalidError](err)
	if !ok || len(invalid.Fields) != 3 {
		t.Errorf("error %v, want an InvalidError with three fields", err)
	}
}

// The recordings are in Git, where everyone can read them.
func TestRecordingsHaveNoSecrets(t *testing.T) {
	files, err := filepath.Glob("testdata/recorded/*")
	if err != nil || len(files) == 0 {
		t.Fatalf("there are no recordings, error %v", err)
	}
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, word := range []string{"authorization", "bearer", "cookie", "session"} {
			if strings.Contains(strings.ToLower(string(content)), word) {
				t.Errorf("%s contains %q", file, word)
			}
		}
	}
}
