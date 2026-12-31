package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"example.com/pigura/internal/models"
)

func TestHandle(t *testing.T) {
	secret := errors.New("no connection to 10.0.0.7")
	public := &visitorError{http.StatusBadRequest, "This form can't be read.", secret}
	tests := []struct {
		name   string
		err    error
		status int
		body   string
	}{
		{"for the visitor", public, http.StatusBadRequest, "<h1>This form can&#39;t be read.</h1>"},
		{"wrapped", fmt.Errorf("sign in: %w", public), http.StatusBadRequest, "<h1>This form can&#39;t be read.</h1>"},
		{"only for the log", secret, http.StatusInternalServerError, "<h1>Something went wrong.</h1>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			out := logged(t, func() {
				handle(func(http.ResponseWriter, *http.Request) error { return tt.err })(w, httptest.NewRequest("GET", "/", nil))
			})
			body := w.Body.String()
			if w.Code != tt.status || !strings.Contains(body, tt.body) || strings.Contains(body, "10.0.0.7") {
				t.Errorf("got %d %q", w.Code, body)
			}
			if !strings.Contains(out, "10.0.0.7") {
				t.Errorf("the log is %q", out)
			}
			number := regexp.MustCompile("<strong>(.+)</strong>").FindStringSubmatch(body)
			if internal := tt.status == http.StatusInternalServerError; internal != (number != nil) || internal && !strings.Contains(out, "error "+number[1]+": ") {
				t.Errorf("the page has the number %q, and the log is %q", number, out)
			}
		})
	}
}

func TestHandleNotFound(t *testing.T) {
	w := httptest.NewRecorder()
	out := logged(t, func() {
		handle(func(http.ResponseWriter, *http.Request) error {
			return fmt.Errorf("find a gallery: %w", models.ErrNotFound)
		})(w, httptest.NewRequest("GET", "/galleries/7", nil))
	})
	if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "There is no page at /galleries/7.") || out != "" {
		t.Errorf("got %d %q, and the log is %q", w.Code, w.Body, out)
	}
}

func TestHandleWithoutAnError(t *testing.T) {
	w := httptest.NewRecorder()
	handle(func(w http.ResponseWriter, _ *http.Request) error {
		w.WriteHeader(http.StatusTeapot)
		return nil
	})(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != http.StatusTeapot || w.Body.Len() != 0 {
		t.Errorf("got %d %q", w.Code, w.Body)
	}
}
