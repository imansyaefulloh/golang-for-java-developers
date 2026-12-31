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
	w := post(app, "/sign-up", url.Values{"email": {" dewi@mail.example "}, "password": {"correct horse"}})
	if to := w.Header().Get("Location"); w.Code != http.StatusSeeOther || to != "/signed-up" {
		t.Errorf("got %d to %q", w.Code, to)
	}
	if n := app.Users.Count(); n != 1 {
		t.Errorf("%d users, want 1", n)
	}
}

func TestSignUpWithProblems(t *testing.T) {
	tests := []struct {
		name, path string
		form       url.Values
		status     int
		body       string
	}{
		{"short password", "/sign-up", url.Values{"email": {"dewi@mail.example"}, "password": {"secret"}}, http.StatusUnprocessableEntity, `value="dewi@mail.example"`},
		{"script as email", "/sign-up", url.Values{"email": {`"><script>`}, "password": {"correct horse"}}, http.StatusUnprocessableEntity, `value="&#34;&gt;&lt;script&gt;"`},
		{"data in the address", "/sign-up?email=dewi@mail.example&password=correct+horse", url.Values{}, http.StatusUnprocessableEntity, `value=""`},
		{"too much data", "/sign-up", url.Values{"email": {strings.Repeat("a", 20_000)}}, http.StatusBadRequest, "can't be read"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newApp()
			w := post(app, tt.path, tt.form)
			body := w.Body.String()
			if w.Code != tt.status || !strings.Contains(body, tt.body) {
				t.Errorf("got %d %q, want %d with %q", w.Code, body, tt.status, tt.body)
			}
			if password := tt.form.Get("password"); password != "" && strings.Contains(body, password) {
				t.Error("the page shows the password")
			}
			if n := app.Users.Count(); n != 0 {
				t.Errorf("%d users, want none", n)
			}
		})
	}
}

// fullStore is a UserStore that can't take anybody.
type fullStore struct{}

func (fullStore) Add(string) error { return errors.New("the disk is full") }
func (fullStore) Count() int       { return 0 }

func TestSignUpFails(t *testing.T) {
	w := post(App{Users: fullStore{}}, "/sign-up", url.Values{"email": {"dewi@mail.example"}, "password": {"correct horse"}})
	if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "disk") {
		t.Errorf("got %d %q", w.Code, w.Body)
	}
}
