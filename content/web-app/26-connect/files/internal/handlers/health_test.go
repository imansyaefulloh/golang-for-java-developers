package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeDB answers a ping with an error, or with nil.
type fakeDB struct{ err error }

func (db fakeDB) Ping(context.Context) error { return db.err }

func TestHealth(t *testing.T) {
	tests := []struct {
		err    error
		status int
		body   string
	}{
		{nil, http.StatusOK, "ok\n"},
		{errors.New("password of pigura is wrong"), http.StatusServiceUnavailable, "no database\n"},
	}
	for _, tt := range tests {
		app := newApp()
		app.DB = fakeDB{tt.err}
		w := httptest.NewRecorder()
		app.Routes().ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
		if w.Code != tt.status || !strings.HasPrefix(w.Body.String(), tt.body) {
			t.Errorf("got %d %q, want %d %q", w.Code, w.Body, tt.status, tt.body)
		}
	}
}
