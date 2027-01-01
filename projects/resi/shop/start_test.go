package main

import (
	"context"
	"net/http/httptest"
	"strings"
	"time"

	"example.com/resi/courier/couriertest"
)

// newApp returns an app that lives in memory, and its courier.
func newApp() (*app, *couriertest.Courier) {
	c := couriertest.New()
	return newAppWith(newMemoryStore(), c), c
}

// newAppWith returns an app with another store or courier. Its clock stands still.
func newAppWith(s storage, c courierService) *app {
	now := func() time.Time { return monday }
	return &app{store: s, courier: c, now: now, password: "test"}
}

// visit sends a request with the right password, and a form if there is one.
func (a *app) visit(method, path, form string) *httptest.ResponseRecorder {
	return a.visitWith(context.Background(), method, path, form)
}

// visitWith is visit for a visitor who may leave early.
func (a *app) visitWith(ctx context.Context, method, path, form string) *httptest.ResponseRecorder {
	r := httptest.NewRequestWithContext(ctx, method, path, strings.NewReader(form))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.SetBasicAuth("shop", "test")
	w := httptest.NewRecorder()
	a.routes().ServeHTTP(w, r)
	return w
}
