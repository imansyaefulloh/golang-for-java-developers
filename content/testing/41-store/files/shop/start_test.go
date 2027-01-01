package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// newApp returns an app with an empty database, and a courier that always says the same.
func newApp(t *testing.T) *app {
	t.Helper()
	courier := httptest.NewTestServer(t, http.HandlerFunc(sameAnswer))
	return &app{
		store:      newStore(t),
		client:     courier.Client(),
		courierURL: "https://courier.example",
		password:   "test",
	}
}

func sameAnswer(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, `{"number": "RSI123456782"}`)
		return
	}
	io.WriteString(w, `{"status": "on the way", "events": [
		{"at": "2027-01-04T02:15:00Z", "place": "Bandung", "status": "announced"},
		{"at": "2027-01-04T19:40:00Z", "place": "Semarang", "status": "on the way"}
	]}`)
}

// visit sends a request with the right password, and a form if there is one.
func (a *app) visit(method, path, form string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(form))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.SetBasicAuth("shop", "test")
	w := httptest.NewRecorder()
	a.routes().ServeHTTP(w, r)
	return w
}
