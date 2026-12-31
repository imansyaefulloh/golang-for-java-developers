package handlers

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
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
