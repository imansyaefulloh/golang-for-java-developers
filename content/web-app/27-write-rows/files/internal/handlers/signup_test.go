package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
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
	users := &fakeUsers{}
	w := post(App{Users: users}, "/sign-up", url.Values{"email": {" Dewi@Mail.example "}, "password": {"correct horse"}})
	if to := w.Header().Get("Location"); w.Code != http.StatusSeeOther || to != "/signed-up" {
		t.Errorf("got %d to %q", w.Code, to)
	}
	if !slices.Equal(users.emails, []string{"dewi@mail.example"}) {
		t.Errorf("users are %q", users.emails)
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
			users := &fakeUsers{}
			w := post(App{Users: users}, tt.path, tt.form)
			body := w.Body.String()
			if w.Code != tt.status || !strings.Contains(body, tt.body) {
				t.Errorf("got %d %q, want %d with %q", w.Code, body, tt.status, tt.body)
			}
			if password := tt.form.Get("password"); password != "" && strings.Contains(body, password) {
				t.Error("the page shows the password")
			}
			if len(users.emails) != 0 {
				t.Errorf("users are %q, want none", users.emails)
			}
		})
	}
}

func TestSignUpFails(t *testing.T) {
	full := &fakeUsers{err: errors.New("the disk is full")}
	w := post(App{Users: full}, "/sign-up", url.Values{"email": {"dewi@mail.example"}, "password": {"correct horse"}})
	if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "disk") {
		t.Errorf("got %d %q", w.Code, w.Body)
	}
}
