package search

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
)

// visit asks for the page. It also returns the names that the page looked for.
func visit(name string, parcels ...string) (status int, page string, asked []string) {
	w := httptest.NewRecorder()
	Page(func(name string) []string {
		asked = append(asked, name)
		return parcels
	}).ServeHTTP(w, httptest.NewRequest("GET", "/?"+url.Values{"q": {name}}.Encode(), nil))
	return w.Code, w.Body.String(), asked
}

func TestSearch(t *testing.T) {
	for name, test := range map[string]struct {
		name    string
		parcels []string
		asked   []string
		want    string
	}{
		"found":         {"Sari", []string{"RSI123456782"}, []string{"Sari"}, "RSI123456782"},
		"keeps name":    {"Sari", nil, []string{"Sari"}, `value="Sari"`},
		"nothing":       {"Budi", nil, []string{"Budi"}, "No parcels"},
		"spaces around": {" Sari Dewi  ", nil, []string{"Sari Dewi"}, `value="Sari Dewi"`},
		"empty":         {"", nil, nil, "<form"},
		"only spaces":   {"   ", nil, nil, "<form"},
		"50 characters": {strings.Repeat("é", 50), nil, []string{strings.Repeat("é", 50)}, "No parcels"},
	} {
		t.Run(name, func(t *testing.T) {
			status, page, asked := visit(test.name, test.parcels...)
			if status != http.StatusOK || !slices.Equal(asked, test.asked) {
				t.Errorf("status %d, asked for %q, want %d and %q", status, asked, http.StatusOK, test.asked)
			}
			if !strings.Contains(page, test.want) {
				t.Errorf("the page doesn't contain %q:\n%s", test.want, page)
			}
		})
	}
}

func TestTooLong(t *testing.T) {
	status, _, asked := visit(strings.Repeat("a", 51))
	if status != http.StatusBadRequest || asked != nil {
		t.Errorf("status %d, asked for %q, want %d and nothing", status, asked, http.StatusBadRequest)
	}
}

func TestShowsText(t *testing.T) {
	_, page, _ := visit("<b>Sari</b>", "<i>fragile</i>")
	if strings.Contains(page, "<b>") || strings.Contains(page, "<i>") {
		t.Errorf("the page contains tags from outside:\n%s", page)
	}
	if !strings.Contains(page, "&lt;i&gt;fragile") {
		t.Errorf("the parcel is missing:\n%s", page)
	}
}
