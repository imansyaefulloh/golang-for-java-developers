package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// newApp returns an app with an empty database, and a courier that always says the same.
func newApp(t *testing.T) *app {
	t.Helper()
	address := os.Getenv("TEST_DATABASE_URL")
	if address == "" {
		t.Skip("TEST_DATABASE_URL is the address of a database for this test")
	}
	config, err := pgxpool.ParseConfig(address)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = "today"
	db, err := pgxpool.NewWithConfig(t.Context(), config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if _, err := db.Exec(t.Context(), "DROP SCHEMA IF EXISTS today CASCADE; CREATE SCHEMA today; "+schema); err != nil {
		t.Fatal(err)
	}

	courier := httptest.NewTestServer(t, http.HandlerFunc(sameAnswer))
	return &app{
		db:         db,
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
