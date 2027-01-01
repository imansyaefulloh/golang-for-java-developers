package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// These tests pass as long as the six bugs of BUGS.md are there. They are for the
// authors, and the chapters don't show them.

func start(t *testing.T) {
	t.Helper()
	address := os.Getenv("TEST_DATABASE_URL")
	if address == "" {
		t.Skip("TEST_DATABASE_URL is not set, so there is no database to test with")
	}
	config, err := pgxpool.ParseConfig(address)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = "rescue"
	if db, err = pgxpool.NewWithConfig(t.Context(), config); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if _, err := db.Exec(t.Context(), "DROP SCHEMA IF EXISTS rescue CASCADE; CREATE SCHEMA rescue; "+schema); err != nil {
		t.Fatal(err)
	}
	courier := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			w.WriteHeader(http.StatusCreated)
		}
		io.WriteString(w, `{"number": "RSI123456782", "status": "announced", "events": [{"at": "2027-01-01T01:00:00Z", "place": "Bandung", "status": "announced"}]}`)
	}))
	t.Cleanup(courier.Close)
	t.Setenv("COURIER_URL", courier.URL)
	t.Setenv("SHOP_PASSWORD", "test")
}

func visit(handler http.HandlerFunc, r *http.Request, password string) (int, string) {
	r.SetPathValue("number", "RSI123456782")
	r.SetBasicAuth("shop", password)
	w := httptest.NewRecorder()
	handler(w, r)
	return w.Code, w.Body.String()
}

func form() *http.Request {
	r := httptest.NewRequest("POST", "/parcels", strings.NewReader("name=<b>Sari</b>&address=Solo&grams=1200"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return r
}

func TestBugs(t *testing.T) {
	start(t)
	if status, body := visit(create, form(), "test"); status != http.StatusSeeOther {
		t.Fatalf("create: status %d, %s", status, body)
	}
	page := httptest.NewRequest("GET", "/", nil)

	visit(show, page, "test")
	if _, body := visit(show, page, "test"); strings.Count(body, "<li>") != 2 {
		t.Errorf("bug 1 is gone:\n%s", body)
	}
	if status, _ := visit(late, page, "wrong"); status != http.StatusOK {
		t.Errorf("bug 3 is gone: status %d", status)
	}
	if _, body := visit(home, page, "test"); !strings.Contains(body, "<b>Sari</b>") {
		t.Errorf("bug 4 is gone:\n%s", body)
	}
	t.Setenv("PRINTER", "there-is-no-such-program")
	if _, body := visit(printLabel, page, "test"); !strings.Contains(body, "is printed") {
		t.Errorf("bug 6 is gone:\n%s", body)
	}
}

func TestBug2(t *testing.T) {
	start(t)
	db.Close()
	if status, _ := visit(create, form(), "test"); status != http.StatusSeeOther {
		t.Errorf("bug 2 is gone: status %d", status)
	}
}

// At every time of day, one of these two parcels is on the wrong side: in Bandung,
// both were sent five days ago or three, but the code counts days in UTC.
func TestBug5(t *testing.T) {
	start(t)
	zone := time.FixedZone("WIB", 7*60*60)
	y, m, d := time.Now().In(zone).Date()
	wrong := 0
	for days := 2; days <= 5; days++ {
		for _, hour := range []int{1, 23} {
			sent := time.Date(y, m, d-days, hour, 0, 0, 0, zone)
			if _, err := db.Exec(context.Background(), "TRUNCATE parcels CASCADE"); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(context.Background(), "INSERT INTO parcels VALUES ('RSI123456782', 'Sari', 'Solo', 1, false, 'announced', $1)", sent); err != nil {
				t.Fatal(err)
			}
			_, body := visit(late, httptest.NewRequest("GET", "/late", nil), "test")
			if got, want := strings.Contains(body, "RSI"), days > 3; got != want {
				wrong++
				fmt.Printf("sent %d days ago at %d:00, late %t\n", days, hour, got)
			}
		}
	}
	if wrong == 0 {
		t.Error("bug 5 is gone")
	}
}
