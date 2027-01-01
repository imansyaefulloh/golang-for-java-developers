package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"example.com/resi/courier/couriertest"
)

// TestStory uses the whole program as a person does: with a real database,
// real connections, and another process that prints.
func TestStory(t *testing.T) {
	c := couriertest.New()
	courier := httptest.NewServer(couriertest.Handler(c))
	defer courier.Close()
	paper := filepath.Join(t.TempDir(), "paper.txt")
	s := settings()
	s["DATABASE_URL"] = testDatabase(t)
	s["COURIER_URL"] = courier.URL
	s["PRINTER"] = testPrinter(t, paper)
	address, stop := startShop(t, s)
	shop := browser{t, address}

	// The shop sends a parcel.
	page := shop.send("/parcels", url.Values{
		"name": {"Sari Dewi"}, "address": {"Jalan Kaliurang 5\nYogyakarta"}, "grams": {"1200"},
	})
	number := regexp.MustCompile(`RSI\d{9}`).FindString(page)
	if number == "" || !strings.Contains(page, "Sari Dewi") {
		t.Fatalf("the new parcel isn't in the list:\n%s", page)
	}

	// Its label is printed.
	shop.send("/parcels/"+number+"/print", nil)
	label, err := os.ReadFile(paper)
	if err != nil || !strings.Contains(string(label), number) {
		t.Errorf("the label has no number, error %v:\n%s", err, label)
	}

	// The courier delivers it, and the shop sees its whole way.
	c.Move(number, "Semarang", "on the way")
	c.Move(number, "Yogyakarta", "delivered")
	page = shop.get("/parcels/" + number)
	for _, want := range []string{"Bandung, announced", "Semarang, on the way", "Yogyakarta, delivered"} {
		if !strings.Contains(page, want) {
			t.Errorf("the page doesn't contain %q:\n%s", want, page)
		}
	}

	// After a new start, everything is still there.
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	shop.address, _ = startShop(t, s)
	if page := shop.get("/"); !strings.Contains(page, "<td>delivered</td>") {
		t.Errorf("the list doesn't show the delivered parcel:\n%s", page)
	}
}

// browser visits pages of the shop with the right password.
type browser struct {
	t       *testing.T
	address string
}

func (b browser) get(path string) string {
	b.t.Helper()
	return b.visit(http.MethodGet, path, nil)
}

// send sends a form, and returns the page to which the answer leads.
func (b browser) send(path string, form url.Values) string {
	b.t.Helper()
	return b.visit(http.MethodPost, path, form)
}

func (b browser) visit(method, path string, form url.Values) string {
	b.t.Helper()
	request, err := http.NewRequestWithContext(b.t.Context(), method, b.address+path, strings.NewReader(form.Encode()))
	if err != nil {
		b.t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.SetBasicAuth("shop", "test")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		b.t.Fatal(err)
	}
	defer response.Body.Close()
	page, err := io.ReadAll(response.Body)
	if err != nil {
		b.t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK {
		b.t.Fatalf("%s %s: status %d\n%s", method, path, response.StatusCode, page)
	}
	return string(page)
}
