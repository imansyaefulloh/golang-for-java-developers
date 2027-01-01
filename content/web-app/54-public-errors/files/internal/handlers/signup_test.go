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
	users := &fakeUsers{}
	app := newApp()
	app.Users = users
	w := post(app, "/sign-up", url.Values{"email": {" Dewi@Mail.example "}, "password": {"correct horse"}})
	if to := w.Header().Get("Location"); w.Code != http.StatusSeeOther || to != "/account" {
		t.Errorf("got %d to %q", w.Code, to)
	}
	if len(users.all) != 1 || users.all[0].Email != "dewi@mail.example" || users.all[0].password != "correct horse" {
		t.Errorf("users are %+v", users.all)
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
		{"too much data", "/sign-up", url.Values{"email": {strings.Repeat("a", 20_000)}}, http.StatusBadRequest, "This form can&#39;t be read."},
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
			if len(users.all) != 0 {
				t.Errorf("users are %+v, want none", users.all)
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

func TestSignUpWithATakenAddress(t *testing.T) {
	app := newApp(dewi)
	w := post(app, "/sign-up", url.Values{"email": {"DEWI@mail.example"}, "password": {"battery staple"}})
	body := w.Body.String()
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(body, "This email address already has an account.") || !strings.Contains(body, `value="dewi@mail.example"`) {
		t.Errorf("got %d %q", w.Code, body)
	}
	if len(w.Result().Cookies()) != 0 {
		t.Error("the stranger is signed in")
	}
}
