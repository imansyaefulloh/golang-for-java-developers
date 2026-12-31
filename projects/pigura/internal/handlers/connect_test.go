package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"example.com/pigura/internal/oauth"
	"example.com/pigura/internal/provider"
)

// withService lets users connect an account at a provider of this test.
func withService(t *testing.T, app App) App {
	t.Helper()
	server := httptest.NewServer(provider.New(app.BaseURL + "/oauth/callback").Routes())
	t.Cleanup(server.Close)
	app.OAuth = oauth.Practice(server.URL, app.BaseURL)
	app.Connections = &fakeConnections{users: map[string]int64{}, names: map[int64]string{}}
	return app
}

// allow does what a person does at the provider. It returns the path of our app to which the provider sends the browser.
func allow(t *testing.T, started *httptest.ResponseRecorder, login string) string {
	t.Helper()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	w, err := client.PostForm(started.Header().Get("Location"), url.Values{"login": {login}})
	if err != nil {
		t.Fatal(err)
	}
	defer w.Body.Close()
	to, err := w.Location()
	if err != nil {
		t.Fatalf("got %s, error %v", w.Status, err)
	}
	return to.RequestURI()
}

// both returns an answer with the cookies of two, as if they came one after the other.
func both(first, second *httptest.ResponseRecorder) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	for _, before := range []*httptest.ResponseRecorder{first, second} {
		for _, cookie := range before.Result().Cookies() {
			http.SetCookie(w, cookie)
		}
	}
	return w
}

func TestConnectAnAccount(t *testing.T) {
	app := withService(t, newApp(dewi, budi))
	user := signIn(t, app, "dewi@mail.example")
	started := submit(app, "/account/connect", nil, user)
	done := open(app, allow(t, started, "dewi"), both(user, started))
	if to := done.Header().Get("Location"); done.Code != http.StatusSeeOther || to != "/account" {
		t.Fatalf("got %d to %q: %s", done.Code, to, done.Body)
	}
	if body := open(app, "/account", user).Body.String(); !strings.Contains(body, "You are connected as dewi.") {
		t.Errorf("the page is %q", body)
	}

	// Nobody else can have the same account.
	other := signIn(t, app, "budi@mail.example")
	started = submit(app, "/account/connect", nil, other)
	if w := open(app, allow(t, started, "dewi"), both(other, started)); w.Code != http.StatusConflict {
		t.Errorf("the account of somebody else: got %d", w.Code)
	}

	submit(app, "/account/disconnect", nil, user)
	if body := open(app, "/account", user).Body.String(); !strings.Contains(body, "Connect Practice") {
		t.Errorf("after disconnecting, the page is %q", body)
	}
}

func TestSignInWithAnAccount(t *testing.T) {
	app := withService(t, newApp(dewi, budi))
	nobody := post(app, "/sign-in", nil)
	if body := open(app, "/sign-in", nobody).Body.String(); !strings.Contains(body, "Sign in with Practice") {
		t.Errorf("the page is %q", body)
	}
	try := func(login string) *httptest.ResponseRecorder {
		started := post(app, "/sign-in/service", nil)
		return open(app, allow(t, started, login), started)
	}
	if w := try("dewi"); w.Header().Get("Location") != "/sign-in" || !strings.Contains(open(app, "/sign-in", w).Body.String(), "connected yet") {
		t.Errorf("before connecting: got %d to %q", w.Code, w.Header().Get("Location"))
	}

	user := signIn(t, app, "dewi@mail.example")
	started := submit(app, "/account/connect", nil, user)
	path := allow(t, started, "dewi")
	if w := open(app, path, started); w.Header().Get("Location") != "/sign-in" {
		t.Errorf("connecting after the session has ended: got %d to %q", w.Code, w.Header().Get("Location"))
	}
	started = submit(app, "/account/connect", nil, user)
	open(app, allow(t, started, "dewi"), both(user, started))

	if body := open(app, "/account", try("dewi")).Body.String(); !strings.Contains(body, "You are signed in as dewi@mail.example.") {
		t.Errorf("the account page is %q", body)
	}
	if w := try("budi"); w.Header().Get("Location") != "/sign-in" {
		t.Errorf("somebody else: got %d to %q", w.Code, w.Header().Get("Location"))
	}
	app.Connections = &fakeConnections{err: errors.New("no connection to 10.0.0.7")}
	if w := try("dewi"); w.Code != http.StatusInternalServerError {
		t.Errorf("without a database: got %d", w.Code)
	}
}

func TestCancelConnecting(t *testing.T) {
	app := withService(t, newApp(dewi))
	user := signIn(t, app, "dewi@mail.example")
	started := submit(app, "/account/connect", nil, user)
	w := open(app, allow(t, started, ""), both(user, started))
	if w.Code != http.StatusSeeOther || len(app.Connections.(*fakeConnections).users) != 0 {
		t.Errorf("got %d and %v", w.Code, app.Connections)
	}
}

// Budi allows the provider to connect his account, but sends the last address to Dewi instead of opening it.
func TestNobodyConnectsTheirAccountToOthers(t *testing.T) {
	app := withService(t, newApp(dewi, budi))
	attacker, victim := signIn(t, app, "budi@mail.example"), signIn(t, app, "dewi@mail.example")
	trap := allow(t, submit(app, "/account/connect", nil, attacker), "budi")
	hasStarted := both(victim, submit(app, "/account/connect", nil, victim))
	for name, browser := range map[string]*httptest.ResponseRecorder{"without a state": victim, "with another state": hasStarted} {
		if w := open(app, trap, browser); w.Code != http.StatusBadRequest {
			t.Errorf("%s: got %d", name, w.Code)
		}
	}
	if w := open(app, "/oauth/callback?state=&code=x", victim); w.Code != http.StatusBadRequest {
		t.Errorf("an empty state: got %d", w.Code)
	}
	if all := app.Connections.(*fakeConnections).users; len(all) != 0 {
		t.Errorf("connected %v", all)
	}
}

func TestConnectingFails(t *testing.T) {
	app := withService(t, newApp(dewi))
	user := signIn(t, app, "dewi@mail.example")
	started := submit(app, "/account/connect", nil, user)
	path := allow(t, started, "dewi")
	path = strings.Replace(path, "code=", "code=wrong", 1)
	if w := open(app, path, both(user, started)); w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), "Practice didn&#39;t tell us") {
		t.Errorf("a wrong code: got %d %q", w.Code, w.Body)
	}

	started = submit(app, "/account/connect", nil, user)
	path = allow(t, started, "dewi")
	app.Connections = &fakeConnections{err: errors.New("no connection to 10.0.0.7")}
	for name, w := range map[string]*httptest.ResponseRecorder{
		"connect":    open(app, path, both(user, started)),
		"account":    open(app, "/account", user),
		"disconnect": submit(app, "/account/disconnect", nil, user),
	} {
		if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "10.0.0.7") {
			t.Errorf("%s without a database: got %d %q", name, w.Code, w.Body)
		}
	}
}

func TestWithoutAService(t *testing.T) {
	app := newApp(dewi)
	user := signIn(t, app, "dewi@mail.example")
	if body := open(app, "/account", user).Body.String(); strings.Contains(body, "Connect") {
		t.Errorf("the page is %q", body)
	}
	for name, w := range map[string]*httptest.ResponseRecorder{
		"connect":    submit(app, "/account/connect", nil, user),
		"disconnect": submit(app, "/account/disconnect", nil, user),
		"callback":   open(app, "/oauth/callback", user),
	} {
		if w.Code != http.StatusNotFound {
			t.Errorf("%s: got %d", name, w.Code)
		}
	}
}
