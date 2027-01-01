package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"example.com/pigura/internal/models"
)

var dewi = fakeUser{models.User{ID: 1, Email: "dewi@mail.example"}, "correct horse"}

func TestSignIn(t *testing.T) {
	const wrong = "The email address or the password is wrong."
	tests := []struct {
		name, email, password string
		status                int
		body                  string
	}{
		{"right", " Dewi@Mail.example ", "correct horse", http.StatusSeeOther, ""},
		{"wrong password", "dewi@mail.example", "wrong horse", http.StatusUnprocessableEntity, wrong},
		{"unknown address", "budi@mail.example", "correct horse", http.StatusUnprocessableEntity, wrong},
		{"keeps the address", "budi@mail.example", "correct horse", http.StatusUnprocessableEntity, `value="budi@mail.example"`},
		{"too much data", strings.Repeat("a", 20_000), "", http.StatusBadRequest, "This form can&#39;t be read."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := post(newApp(dewi), "/sign-in", url.Values{"email": {tt.email}, "password": {tt.password}})
			body := w.Body.String()
			if w.Code != tt.status || !strings.Contains(body, tt.body) {
				t.Errorf("got %d %q, want %d with %q", w.Code, body, tt.status, tt.body)
			}
			if tt.password != "" && strings.Contains(body, tt.password) {
				t.Error("the page shows the password")
			}
		})
	}
}

func TestSignInFails(t *testing.T) {
	broken := &fakeUsers{err: errors.New("no connection to 10.0.0.7")}
	w := post(App{Users: broken}, "/sign-in", url.Values{"email": {"dewi@mail.example"}, "password": {"correct horse"}})
	if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "10.0.0.7") {
		t.Errorf("got %d %q", w.Code, w.Body)
	}
}

// open requests a page with the cookies from an earlier answer.
func open(app App, path string, before *httptest.ResponseRecorder) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", path, nil)
	for _, cookie := range before.Result().Cookies() {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	app.Routes().ServeHTTP(w, r)
	return w
}

func TestHomeGreetsTheUser(t *testing.T) {
	const greeting = "You are signed in as dewi@mail.example."
	app := newApp(dewi)
	for password, want := range map[string]bool{"correct horse": true, "wrong horse": false} {
		signedIn := post(app, "/sign-in", url.Values{"email": {"dewi@mail.example"}, "password": {password}})
		if got := strings.Contains(open(app, "/", signedIn).Body.String(), greeting); got != want {
			t.Errorf("%q: greeting is %t, want %t", password, got, want)
		}
	}
}

func TestOnlyTheTokenCounts(t *testing.T) {
	app := newApp(dewi)
	for _, cookie := range []string{"user=dewi@mail.example", "session=1", "session=token-1", "session="} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Cookie", cookie)
		w := httptest.NewRecorder()
		app.Routes().ServeHTTP(w, r)
		if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "signed in") {
			t.Errorf("%s: got %d %q", cookie, w.Code, w.Body)
		}
	}
}

func TestSessionsFail(t *testing.T) {
	app := newApp(dewi)
	signedIn := post(app, "/sign-in", url.Values{"email": {"dewi@mail.example"}, "password": {"correct horse"}})
	app.Sessions = &fakeSessions{err: errors.New("no connection to 10.0.0.7")}
	answers := map[string]*httptest.ResponseRecorder{
		"home":    open(app, "/", signedIn),
		"sign in": post(app, "/sign-in", url.Values{"email": {"dewi@mail.example"}, "password": {"correct horse"}}),
	}
	for name, w := range answers {
		if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "10.0.0.7") {
			t.Errorf("%s: got %d %q", name, w.Code, w.Body)
		}
	}
}
