package handlers

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"example.com/pigura/internal/models"
)

// dewi returns a store with one user.
func dewi() *fakeUsers {
	return &fakeUsers{all: []fakeUser{{models.User{ID: 1, Email: "dewi@mail.example"}, "correct horse"}}}
}

func TestSignIn(t *testing.T) {
	const wrong = "The email address or the password is wrong."
	tests := []struct {
		name, email, password string
		status                int
		body                  string
	}{
		{"right", " Dewi@Mail.example ", "correct horse", http.StatusOK, "You are signed in as dewi@mail.example."},
		{"wrong password", "dewi@mail.example", "wrong horse", http.StatusUnprocessableEntity, wrong},
		{"unknown address", "budi@mail.example", "correct horse", http.StatusUnprocessableEntity, wrong},
		{"keeps the address", "budi@mail.example", "correct horse", http.StatusUnprocessableEntity, `value="budi@mail.example"`},
		{"too much data", strings.Repeat("a", 20_000), "", http.StatusBadRequest, "can't be read"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := post(App{Users: dewi()}, "/sign-in", url.Values{"email": {tt.email}, "password": {tt.password}})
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
