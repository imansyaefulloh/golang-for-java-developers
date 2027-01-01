package clean

import (
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func TestHeader(t *testing.T) {
	original := http.Header{
		"Authorization": {"Bearer SECRET"},
		"Cookie":        {"session=SECRET"},
		"Set-Cookie":    {"session=SECRET", "other=SECRET"},
		"Accept":        {"text/html", "application/json"},
	}
	before := original.Clone()
	safe := Header(original)

	// Whether the names of the headers stay isn't promised.
	if text := fmt.Sprint(safe); strings.Contains(text, "SECRET") {
		t.Errorf("there is still a secret in %s", text)
	}
	if got, want := safe["Accept"], before["Accept"]; !reflect.DeepEqual(got, want) {
		t.Errorf("Accept is %q, want %q", got, want)
	}
	if !reflect.DeepEqual(original, before) {
		t.Errorf("the original became %v", original)
	}
}

func TestAddress(t *testing.T) {
	got, err := Address("https://courier.example/v1/parcels?city=Kota+Batu&key=SECRET&page=2&key=SECRET")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "SECRET") {
		t.Errorf("there is still a secret in %s", got)
	}
	u, err := url.Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	if u.Host != "courier.example" || u.Path != "/v1/parcels" {
		t.Errorf("the address became %s", got)
	}
	if query := u.Query(); query.Get("city") != "Kota Batu" || query.Get("page") != "2" {
		t.Errorf("the other parameters became %v", query)
	}
}
