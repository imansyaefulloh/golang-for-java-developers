package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/pigura/internal/models"
	"example.com/pigura/internal/photos"
)

// newApp returns an app with these users. The first one has two galleries, and only one is published.
func newApp(all ...fakeUser) App {
	users := &fakeUsers{all: all}
	return App{
		DB:       fakeDB{},
		Users:    users,
		Sessions: &fakeSessions{users: users, tokens: map[string]int64{}},
		Resets:   &fakeResets{users: users},
		Galleries: &fakeGalleries{all: []models.Gallery{
			{ID: 1, UserID: 1, Title: "A day at the sea", Published: true},
			{ID: 2, UserID: 1, Title: "Birthday"},
		}},
		Photos:  photos.Store{Dir: "no-such-folder"},
		Mailer:  &fakeMailer{},
		Jobs:    &Jobs{},
		BaseURL: "https://pigura.example",
	}
}

// send passes a request to a new app, without a network.
func send(method, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	newApp().Routes().ServeHTTP(w, httptest.NewRequest(method, path, nil))
	return w
}

func TestRoutes(t *testing.T) {
	tests := []struct {
		method, path string
		status       int
		body         string // a part of it
	}{
		{"GET", "/", http.StatusOK, "<h1>Pigura</h1>"},
		{"HEAD", "/", http.StatusOK, ""},
		{"GET", "/contact", http.StatusOK, "mailto:hello@pigura.example"},
		{"POST", "/contact", http.StatusMethodNotAllowed, ""},
		{"GET", "/questions", http.StatusOK, "<h1>Questions</h1>"},
		{"GET", "/questions", http.StatusOK, "Only you, until you publish a gallery."},
		{"GET", "/sign-up", http.StatusOK, `<form method="post" action="/sign-up"`},
		{"GET", "/sign-in", http.StatusOK, `<form method="post" action="/sign-in"`},
		{"GET", "/forgot-password", http.StatusOK, `<form method="post" action="/forgot-password"`},
		{"GET", "/reset-sent", http.StatusOK, "If this address has an account"},
		{"GET", "/account", http.StatusSeeOther, ""},
		{"GET", "/sign-out", http.StatusMethodNotAllowed, ""},
		{"GET", "/galleries", http.StatusOK, `<a href="/galleries/1">A day at the sea</a>`},
		{"GET", "/galleries/1", http.StatusOK, "<h1>A day at the sea</h1>"},
		{"GET", "/galleries/2", http.StatusNotFound, "Page not found"},
		{"GET", "/galleries/3", http.StatusNotFound, "Page not found"},
		{"GET", "/galleries/cats", http.StatusNotFound, "Page not found"},
		{"GET", "/nope", http.StatusNotFound, "There is no page at /nope."},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			w := send(tt.method, tt.path)
			if w.Code != tt.status {
				t.Errorf("status %d, want %d", w.Code, tt.status)
			}
			if !strings.Contains(w.Body.String(), tt.body) {
				t.Errorf("body %q doesn't contain %q", w.Body, tt.body)
			}
		})
	}
}

func TestPagesAreHTML(t *testing.T) {
	want := "text/html; charset=utf-8"
	if got := send("GET", "/contact").Header().Get("Content-Type"); got != want {
		t.Errorf("Content-Type is %q, want %q", got, want)
	}
}

func TestPersonalPagesAreNotStored(t *testing.T) {
	for path, want := range map[string]string{"/galleries/1": "no-store", "/account": "no-store", "/contact": ""} {
		if got := send("GET", path).Header().Get("Cache-Control"); got != want {
			t.Errorf("Cache-Control of %s is %q, want %q", path, got, want)
		}
	}
}

func TestAddressStaysText(t *testing.T) {
	body := send("GET", "/%3Cscript%3Ealert(1)%3C/script%3E").Body.String()
	if want := "/&lt;script&gt;alert(1)&lt;/script&gt;"; !strings.Contains(body, want) {
		t.Errorf("body %q doesn't contain %q", body, want)
	}
}

func TestPagesAreComplete(t *testing.T) {
	for _, path := range []string{"/", "/contact", "/questions", "/galleries/1", "/galleries/2", "/nope"} {
		body := send("GET", path).Body.String()
		if !strings.HasPrefix(body, "<!doctype html>") || !strings.HasSuffix(body, "</html>\n") {
			t.Errorf("%s isn't a complete page: %q", path, body)
		}
	}
}

func TestPagesShareTheLayout(t *testing.T) {
	titles := map[string]string{
		"/":            "A home for your photos",
		"/contact":     "Contact",
		"/questions":   "Questions",
		"/sign-up":     "Sign up",
		"/sign-in":     "Sign in",
		"/galleries/1": "A day at the sea",
		"/nope":        "Page not found",
	}
	for path, title := range titles {
		body := send("GET", path).Body.String()
		for _, want := range []string{"<title>" + title + " · Pigura</title>", `href="/contact">Contact</a>`} {
			if !strings.Contains(body, want) {
				t.Errorf("%s doesn't contain %s", path, want)
			}
		}
	}
}
