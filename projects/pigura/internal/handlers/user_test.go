package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"example.com/pigura/internal/models"
)

func TestNavigationKnowsTheUser(t *testing.T) {
	app := newApp(dewi)
	signedIn := post(app, "/sign-in", url.Values{"email": {"dewi@mail.example"}, "password": {"correct horse"}})
	nobody := post(app, "/sign-in", nil)
	for _, path := range []string{"/", "/contact", "/questions", "/nope"} {
		w := open(app, path, signedIn)
		if body := w.Body.String(); !strings.Contains(body, ">Your account</a>") || strings.Contains(body, ">Sign in</a>") {
			t.Errorf("%s doesn't know the user: %s", path, body)
		}
		if got := w.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("%s: Cache-Control is %q", path, got)
		}
		w = open(app, path, nobody)
		if body := w.Body.String(); strings.Contains(body, ">Your account</a>") || !strings.Contains(body, ">Sign in</a>") {
			t.Errorf("%s knows a user: %s", path, body)
		}
	}
}

func TestStrangersNeedNoDatabase(t *testing.T) {
	if w := send("GET", "/"); w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "" {
		t.Errorf("got %d with Cache-Control %q", w.Code, w.Header().Get("Cache-Control"))
	}
}

// postAs sends an empty form with the cookies from an earlier answer.
func postAs(app App, path string, before *httptest.ResponseRecorder) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", path, nil)
	for _, cookie := range before.Result().Cookies() {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	app.Routes().ServeHTTP(w, r)
	return w
}

func TestWhoMayOpenWhat(t *testing.T) {
	app := newApp(dewi)
	signedIn := post(app, "/sign-in", url.Values{"email": {"dewi@mail.example"}, "password": {"correct horse"}})
	nobody := post(app, "/sign-in", nil)
	tests := []struct {
		path              string
		stranger, visitor string // where they are sent to
	}{
		{"/account", "/sign-in", ""},
		{"/sign-in", "", "/account"},
		{"/sign-up", "", "/account"},
		{"/contact", "", ""},
	}
	for _, tt := range tests {
		if to := open(app, tt.path, nobody).Header().Get("Location"); to != tt.stranger {
			t.Errorf("%s sends strangers to %q, want %q", tt.path, to, tt.stranger)
		}
		if to := open(app, tt.path, signedIn).Header().Get("Location"); to != tt.visitor {
			t.Errorf("%s sends users to %q, want %q", tt.path, to, tt.visitor)
		}
	}
	if to := postAs(app, "/account/sign-out-everywhere", nobody).Header().Get("Location"); to != "/sign-in" {
		t.Errorf("a stranger is sent to %q", to)
	}
}

func TestSignOutEverywhere(t *testing.T) {
	budi := fakeUser{models.User{ID: 2, Email: "budi@mail.example"}, "correct horse"}
	app := newApp(dewi, budi)
	signIn := func(email string) *httptest.ResponseRecorder {
		return post(app, "/sign-in", url.Values{"email": {email}, "password": {"correct horse"}})
	}
	phone, laptop, other := signIn("dewi@mail.example"), signIn("dewi@mail.example"), signIn("budi@mail.example")
	if w := postAs(app, "/account/sign-out-everywhere", laptop); w.Code != http.StatusSeeOther {
		t.Fatalf("got %d %q", w.Code, w.Body)
	}
	for name, tt := range map[string]struct {
		device *httptest.ResponseRecorder
		status int
	}{"phone": {phone, http.StatusSeeOther}, "laptop": {laptop, http.StatusSeeOther}, "budi": {other, http.StatusOK}} {
		if w := open(app, "/account", tt.device); w.Code != tt.status {
			t.Errorf("%s: status %d, want %d", name, w.Code, tt.status)
		}
	}
}
