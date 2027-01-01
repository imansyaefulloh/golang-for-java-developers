package quote

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// price calls Price with a server that gives one answer.
func price(t *testing.T, city string, status int, answer string) (int, error) {
	t.Helper()
	server := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/quote" {
			t.Errorf("the request is %s %s, want GET /quote", r.Method, r.URL.Path)
		}
		if got := r.URL.Query(); got.Get("to") != city || got.Get("grams") != "1200" || len(got) != 2 {
			t.Errorf("the parameters are %v, want to=%s and grams=1200", got, city)
		}
		if got := r.Header.Get("X-Key"); got != "test-key" {
			t.Errorf("X-Key is %q, want test-key", got)
		}
		w.WriteHeader(status)
		io.WriteString(w, answer)
	}))
	return Price(t.Context(), server.Client(), "https://quotes.example", "test-key", city, 1200)
}

func TestPrice(t *testing.T) {
	for _, city := range []string{"Bandung", "Bandung&grams=1", "Kota Batu"} {
		got, err := price(t, city, 200, `{"price": 18000}`)
		if got != 18000 || err != nil {
			t.Errorf("the price to %s is %d, %v, want 18000", city, got, err)
		}
	}
}

func TestFreeParcel(t *testing.T) {
	if got, err := price(t, "Solo", 200, `{"price": 0}`); got != 0 || err != nil {
		t.Errorf("the price is %d, %v, want 0", got, err)
	}
}

func TestNoPrice(t *testing.T) {
	for _, test := range []struct {
		status int
		answer string
	}{{500, `{"price": 1}`}, {202, `{"price": 1}`}, {200, `{}`}, {200, `<h1>`}} {
		if got, err := price(t, "Solo", test.status, test.answer); err == nil {
			t.Errorf("status %d with %s is the price %d, want an error", test.status, test.answer, got)
		}
	}
}
