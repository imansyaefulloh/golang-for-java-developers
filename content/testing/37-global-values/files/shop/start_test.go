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

// swap gives a global variable another value until the test ends.
func swap[T any](t *testing.T, variable *T, value T) {
	t.Helper()
	before := *variable
	*variable = value
	t.Cleanup(func() { *variable = before })
}

// start gives the app an empty database, and a courier that always says the same.
// The test can't run in parallel with others, because all share these values.
func start(t *testing.T) {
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
	pool, err := pgxpool.NewWithConfig(t.Context(), config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	swap(t, &db, pool)
	if _, err := db.Exec(t.Context(), "DROP SCHEMA IF EXISTS today CASCADE; CREATE SCHEMA today; "+schema); err != nil {
		t.Fatal(err)
	}

	courier := httptest.NewTestServer(t, http.HandlerFunc(sameAnswer))
	swap(t, &client, courier.Client())
	t.Setenv("COURIER_URL", "https://courier.example")
	t.Setenv("SHOP_PASSWORD", "test")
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
func visit(method, path, form string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(form))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.SetBasicAuth("shop", "test")
	w := httptest.NewRecorder()
	routes().ServeHTTP(w, r)
	return w
}
