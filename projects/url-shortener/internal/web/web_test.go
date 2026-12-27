package web

import (
	"context"
	"encoding/json/v2"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"example.com/url-shortener/internal/link"
	"example.com/url-shortener/internal/memory"
)

const base = "http://short.test"

// send sends one request to the app, without a network.
func send(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w
}

func decode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(w.Body.Bytes(), &value); err != nil {
		t.Fatalf("the answer isn't JSON: %v", err)
	}
	return value
}

func TestShortenFollowAndShow(t *testing.T) {
	h := NewHandler(memory.New(), base)

	w := send(h, "POST", "/api/links", `{"url": "https://go.dev/doc"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	created := decode[createResponse](t, w)
	if created.URL != "https://go.dev/doc" || created.ShortURL != base+"/"+created.Code || !link.IsCode(created.Code) {
		t.Errorf("created %+v", created)
	}
	if got := w.Header().Get("Location"); got != created.ShortURL {
		t.Errorf("Location is %q, want %q", got, created.ShortURL)
	}

	for range 2 {
		w = send(h, "GET", "/"+created.Code, "")
		if w.Code != http.StatusFound || w.Header().Get("Location") != "https://go.dev/doc" {
			t.Errorf("following: status %d, Location %q", w.Code, w.Header().Get("Location"))
		}
	}

	w = send(h, "GET", "/api/links/"+created.Code, "")
	shown := decode[showResponse](t, w)
	if w.Code != http.StatusOK || shown.URL != "https://go.dev/doc" || shown.Visits != 2 || shown.CreatedAt.IsZero() {
		t.Errorf("status %d, %+v", w.Code, shown)
	}
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name, method, path, body string
		status                   int
		detail                   string
	}{
		{"broken JSON", "POST", "/api/links", `{"url":`, 400, "must be JSON"},
		{"empty body", "POST", "/api/links", "", 400, "must be JSON"},
		{"wrong type", "POST", "/api/links", `{"url": 5}`, 400, "must be JSON"},
		{"two values", "POST", "/api/links", `{"url": "https://go.dev"} {}`, 400, "must be JSON"},
		{"too large", "POST", "/api/links", `{"url": "` + strings.Repeat("a", maxBody) + `"}`, 413, "8 KB"},
		{"no URL", "POST", "/api/links", `{}`, 422, "url is missing"},
		{"script", "POST", "/api/links", `{"url": "javascript:alert(1)"}`, 422, "must start with"},
		{"unknown code", "GET", "/missing", "", 404, "no such link"},
		{"not a code", "GET", "/api/links/%00", "", 404, "no such link"},
		{"unknown path", "GET", "/a/b/c", "", 404, "nothing here"},
		{"wrong method", "DELETE", "/api/links", "", 404, "nothing here"},
	}
	h := NewHandler(memory.New(), base)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkProblem(t, send(h, tt.method, tt.path, tt.body), tt.status, tt.detail)
		})
	}
}

func checkProblem(t *testing.T, w *httptest.ResponseRecorder, status int, detail string) {
	t.Helper()
	if got := w.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Errorf("Content-Type is %q", got)
	}
	body := decode[struct {
		Status int    `json:"status"`
		Title  string `json:"title"`
		Detail string `json:"detail"`
	}](t, w)
	if w.Code != status || body.Status != status || body.Title != http.StatusText(status) || !strings.Contains(body.Detail, detail) {
		t.Errorf("status %d, body %s, want %d and %q", w.Code, w.Body, status, detail)
	}
}

func TestTakenCodes(t *testing.T) {
	store := memory.New()
	if _, err := store.Add(t.Context(), "taken00", "https://go.dev"); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name   string
		taken  int // how many attempts get the taken code
		status int
	}{
		{"four times", 4, http.StatusCreated},
		{"always", 100, http.StatusInternalServerError},
	} {
		t.Run(tt.name, func(t *testing.T) {
			attempts := 0
			h := routes(&handler{store: store, baseURL: base, newCode: func() string {
				attempts++
				if attempts <= tt.taken {
					return "taken00"
				}
				return "free000"
			}})
			w := send(h, "POST", "/api/links", `{"url": "https://go.dev"}`)
			if w.Code != tt.status || attempts != maxAttempts {
				t.Errorf("status %d after %d attempts, want %d after %d", w.Code, attempts, tt.status, maxAttempts)
			}
		})
	}
}

// brokenStore is a database that can't be reached.
type brokenStore struct{ link.Store }

var errBroken = errors.New("secret: password=tea")

func (brokenStore) Visit(context.Context, string) (link.Link, error) {
	return link.Link{}, errBroken
}
func (brokenStore) Ping(context.Context) error { return errBroken }

func TestHealth(t *testing.T) {
	if w := send(NewHandler(memory.New(), base), "GET", "/healthz", ""); w.Code != http.StatusOK {
		t.Errorf("status %d", w.Code)
	}
	checkProblem(t, send(NewHandler(brokenStore{}, base), "GET", "/healthz", ""), 503, "the database doesn't answer")
}

// slowStore answers only when the request is given up.
type slowStore struct{ link.Store }

func (slowStore) Visit(ctx context.Context, _ string) (link.Link, error) {
	<-ctx.Done()
	return link.Link{}, ctx.Err()
}

func TestSlowRequestsEnd(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		w := send(NewHandler(slowStore{}, base), "GET", "/k3X9aQz", "")
		checkProblem(t, w, 500, "something went wrong")
		if took := time.Since(start); took != timeLimit {
			t.Errorf("the request took %v, want %v", took, timeLimit)
		}
	})
}

func TestInternalErrorsStaySecret(t *testing.T) {
	w := send(NewHandler(brokenStore{}, base), "GET", "/k3X9aQz", "")
	checkProblem(t, w, 500, "something went wrong")
	if strings.Contains(w.Body.String(), "secret") {
		t.Errorf("the answer contains the error: %s", w.Body)
	}
}
