package courier_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"net/http"
	"os"
	"testing"

	"example.com/resi/courier"
	"example.com/resi/parcel"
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
		Header:   response.Header,
		Received: received,
	})
	response.Body = io.NopCloser(bytes.NewReader(received)) // The client wants to read it, too.
	return response, nil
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

func TestRecord(t *testing.T) {
	if !*record {
		t.Skip("only with -record")
	}
	var r recorder
	client := courier.New(os.Getenv("COURIER_URL"), os.Getenv("COURIER_KEY"), &http.Client{Transport: &r})

	if _, err := client.Track(t.Context(), "RSI409173267"); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Track(t.Context(), "RSI999999998"); !errors.Is(err, courier.ErrNotFound) {
		t.Fatal(err)
	}
	if _, err := client.Create(t.Context(), parcel.Label{}); err == nil {
		t.Fatal("the courier accepted an empty label")
	}
	r.save(t)
}
