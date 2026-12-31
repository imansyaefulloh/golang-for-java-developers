package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestSignOut(t *testing.T) {
	app := newApp()
	signedUp := post(app, "/sign-up", url.Values{"email": {"dewi@mail.example"}, "password": {"correct horse"}})
	if w := open(app, "/account", signedUp); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "dewi@mail.example") {
		t.Fatalf("after signing up: got %d %q", w.Code, w.Body)
	}

	r := httptest.NewRequest("POST", "/sign-out", nil)
	r.AddCookie(signedUp.Result().Cookies()[0])
	signedOut := httptest.NewRecorder()
	app.Routes().ServeHTTP(signedOut, r)
	if cookie := signedOut.Result().Cookies()[0]; cookie.Name != "session" || cookie.Value != "" || cookie.MaxAge >= 0 {
		t.Errorf("the cookie isn't deleted: %s", cookie)
	}
	// Somebody may have copied the cookie before.
	if w := open(app, "/account", signedUp); w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/sign-in" {
		t.Errorf("the old cookie still works: got %d %q", w.Code, w.Body)
	}
}

func TestSignOutWithoutASession(t *testing.T) {
	if w := post(newApp(), "/sign-out", nil); w.Code != http.StatusSeeOther {
		t.Errorf("got %d %q", w.Code, w.Body)
	}
}

func TestSignOutFails(t *testing.T) {
	app := App{Sessions: &fakeSessions{err: errors.New("no connection to 10.0.0.7")}}
	for method, path := range map[string]string{"POST": "/sign-out", "GET": "/account"} {
		r := httptest.NewRequest(method, path, nil)
		r.Header.Set("Cookie", "session=token-1")
		w := httptest.NewRecorder()
		app.Routes().ServeHTTP(w, r)
		if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "10.0.0.7") {
			t.Errorf("%s %s: got %d %q", method, path, w.Code, w.Body)
		}
	}
}
