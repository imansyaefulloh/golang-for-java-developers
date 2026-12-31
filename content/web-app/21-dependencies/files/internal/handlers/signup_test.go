package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// post sends a form to the app, as a browser does.
func post(app App, path string, form url.Values) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", path, strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	app.Routes().ServeHTTP(w, r)
	return w
}

func TestSignUp(t *testing.T) {
	app := newApp()
	w := post(app, "/sign-up", url.Values{"email": {"dewi@mail.example"}, "password": {"correct horse"}})
	body := w.Body.String()
	if w.Code != http.StatusOK || !strings.Contains(body, "You signed up with dewi@mail.example.") {
		t.Errorf("got %d %q", w.Code, body)
	}
	if strings.Contains(body, "correct horse") {
		t.Error("the page shows the password")
	}
	if n := app.Users.Count(); n != 1 {
		t.Errorf("%d users, want 1", n)
	}
}

func TestSignUpIgnoresTheAddress(t *testing.T) {
	body := post(newApp(), "/sign-up?email=other@mail.example", url.Values{}).Body.String()
	if strings.Contains(body, "other@mail.example") {
		t.Error("the page uses the email from the address")
	}
}

// fullStore is a UserStore that can't take anybody.
type fullStore struct{}

func (fullStore) Add(string) error { return errors.New("the disk is full") }
func (fullStore) Count() int       { return 0 }

func TestSignUpFails(t *testing.T) {
	w := post(App{Users: fullStore{}}, "/sign-up", url.Values{"email": {"dewi@mail.example"}})
	if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "disk") {
		t.Errorf("got %d %q", w.Code, w.Body)
	}
}
