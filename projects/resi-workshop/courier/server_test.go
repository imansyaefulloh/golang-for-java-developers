package main

import (
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	log.SetFlags(0)
	os.Exit(m.Run())
}

// ask sends a request with the right key, and returns the status, the headers and the decoded answer.
func ask(t *testing.T, c *courier, method, path, body string) (int, http.Header, map[string]any) {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer "+c.key)
	w := httptest.NewRecorder()
	c.ServeHTTP(w, r)
	var answer map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &answer); err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	return w.Code, w.Header(), answer
}

const good = `{"from":{"name":"Toko Melati","lines":["Bandung"]},"to":{"name":"Sari","lines":["Solo"]},"grams":1200}`

func TestParcelMoves(t *testing.T) {
	now := time.Date(2027, 1, 1, 8, 0, 0, 0, time.UTC)
	c := newCourier("k", func() time.Time { return now })
	status, _, answer := ask(t, c, "POST", "/v1/parcels", good)
	if status != 201 {
		t.Fatalf("status %d, want 201", status)
	}
	path := "/v1/parcels/" + answer["number"].(string)
	for _, step := range []struct {
		after  time.Duration
		status string
		events int
	}{{0, "announced", 1}, {time.Minute, "on the way", 2}, {2 * time.Minute, "delivered", 3}} {
		now = now.Add(step.after)
		_, _, p := ask(t, c, "GET", path, "")
		if p["status"] != step.status || len(p["events"].([]any)) != step.events {
			t.Errorf("at %v: %v, want %s with %d events", now, p, step.status, step.events)
		}
	}
}

func TestRefusals(t *testing.T) {
	c := newCourier("k", time.Now)
	for _, test := range []struct {
		name, method, path, body string
		want                     int
		field                    string
	}{
		{"unknown", "GET", "/v1/parcels/RSI000000000", "", 404, ""},
		{"no JSON", "POST", "/v1/parcels", "{", 400, ""},
		{"no sender", "POST", "/v1/parcels", strings.Replace(good, "Toko Melati", "", 1), 422, "from"},
		{"no street", "POST", "/v1/parcels", strings.Replace(good, `"Solo"`, "", 1), 422, "to"},
		{"no weight", "POST", "/v1/parcels", strings.Replace(good, "1200", "0", 1), 422, "grams"},
		{"heaviest", "POST", "/v1/parcels", strings.Replace(good, "1200", "30000", 1), 201, ""},
		{"too heavy", "POST", "/v1/parcels", strings.Replace(good, "1200", "30001", 1), 422, "grams"},
	} {
		t.Run(test.name, func(t *testing.T) {
			status, _, answer := ask(t, c, test.method, test.path, test.body)
			if status != test.want {
				t.Errorf("status %d, want %d", status, test.want)
			}
			fields, _ := answer["fields"].(map[string]any)
			if test.field != "" && (len(fields) != 1 || fields[test.field] == nil) {
				t.Errorf("wrong fields %v, want only %s", fields, test.field)
			}
		})
	}
}

func TestKey(t *testing.T) {
	c := newCourier("right", time.Now)
	r := httptest.NewRequest("GET", "/v1/parcels/RSI123456782", nil)
	r.Header.Set("Authorization", "Bearer wrong")
	w := httptest.NewRecorder()
	c.ServeHTTP(w, r)
	if w.Code != 401 {
		t.Errorf("status %d, want 401", w.Code)
	}
}

func TestBusy(t *testing.T) {
	c := newCourier("k", time.Now)
	c.busy = true
	for i, want := range []int{429, 200, 429} {
		status, header, _ := ask(t, c, "GET", "/v1/parcels/RSI123456782", "")
		if status != want || (header.Get("Retry-After") == "1") != (want == 429) {
			t.Errorf("request %d: status %d, header %v, want %d", i+1, status, header, want)
		}
	}
}
