package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// signIn signs in a user with the password of all test users.
func signIn(t *testing.T, app App, email string) *httptest.ResponseRecorder {
	t.Helper()
	w := post(app, "/sign-in", url.Values{"email": {email}, "password": {"correct horse"}})
	if w.Code != http.StatusSeeOther {
		t.Fatalf("signing in: got %d %q", w.Code, w.Body)
	}
	return w
}

// submit sends a form with the cookies from an earlier answer.
func submit(app App, path string, form url.Values, before *httptest.ResponseRecorder) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", path, strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, cookie := range before.Result().Cookies() {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	app.Routes().ServeHTTP(w, r)
	return w
}

func TestCreateAndRenameAGallery(t *testing.T) {
	app := newApp(dewi)
	signedIn := signIn(t, app, "dewi@mail.example")
	if body := open(app, "/galleries/new", signedIn).Body.String(); !strings.Contains(body, `<form method="post" action="/galleries"`) {
		t.Errorf("no form in %q", body)
	}
	created := submit(app, "/galleries", url.Values{"title": {" Mountains "}}, signedIn)
	if to := created.Header().Get("Location"); created.Code != http.StatusSeeOther || to != "/galleries/3/edit" {
		t.Fatalf("got %d to %q", created.Code, to)
	}
	if body := open(app, "/galleries/3/edit", signedIn).Body.String(); !strings.Contains(body, `value="Mountains"`) {
		t.Errorf("the form is %q", body)
	}
	renamed := submit(app, "/galleries/3", url.Values{"title": {"<b>Hills</b>"}}, signedIn)
	if to := renamed.Header().Get("Location"); renamed.Code != http.StatusSeeOther || to != "/galleries/3/edit" {
		t.Errorf("got %d to %q", renamed.Code, to)
	}
	if body := open(app, "/galleries/3/edit", signedIn).Body.String(); !strings.Contains(body, `value="&lt;b&gt;Hills&lt;/b&gt;"`) {
		t.Errorf("the form is %q", body)
	}
}

func TestWrongTitles(t *testing.T) {
	app := newApp(dewi)
	signedIn := signIn(t, app, "dewi@mail.example")
	for _, path := range []string{"/galleries", "/galleries/1"} {
		w := submit(app, path, url.Values{"title": {"  "}}, signedIn)
		if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "Enter a title.") {
			t.Errorf("%s: got %d %q", path, w.Code, w.Body)
		}
		if w := submit(app, path, url.Values{"title": {strings.Repeat("a", 20_000)}}, signedIn); w.Code != http.StatusBadRequest {
			t.Errorf("%s with a huge title: got %d", path, w.Code)
		}
	}
	if g, err := app.Galleries.Find(t.Context(), 1); g.Title != "A day at the sea" || err != nil {
		t.Errorf("found %+v and error %v", g, err)
	}
}

func TestStrangersCannotCreate(t *testing.T) {
	app := newApp(dewi)
	nobody := post(app, "/sign-in", nil)
	for _, path := range []string{"/galleries", "/galleries/1"} {
		if to := submit(app, path, url.Values{"title": {"Mine"}}, nobody).Header().Get("Location"); to != "/sign-in" {
			t.Errorf("%s sends strangers to %q", path, to)
		}
	}
}

func TestUnknownGalleries(t *testing.T) {
	app := newApp(dewi)
	signedIn := signIn(t, app, "dewi@mail.example")
	for _, path := range []string{"/galleries/99/edit", "/galleries/cats/edit"} {
		if w := open(app, path, signedIn); w.Code != http.StatusNotFound {
			t.Errorf("%s: got %d", path, w.Code)
		}
	}
	if w := submit(app, "/galleries/99", url.Values{"title": {"Mine"}}, signedIn); w.Code != http.StatusNotFound {
		t.Errorf("got %d", w.Code)
	}
}

func TestGalleriesWithoutADatabase(t *testing.T) {
	app := newApp(dewi)
	signedIn := signIn(t, app, "dewi@mail.example")
	app.Galleries.(*fakeGalleries).err = errors.New("no connection to 10.0.0.7")
	form := url.Values{"title": {"Mountains"}}
	for name, w := range map[string]*httptest.ResponseRecorder{
		"show":   open(app, "/galleries/1", signedIn),
		"edit":   open(app, "/galleries/1/edit", signedIn),
		"create": submit(app, "/galleries", form, signedIn),
		"update": submit(app, "/galleries/1", form, signedIn),
	} {
		if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "10.0.0.7") {
			t.Errorf("%s: got %d %q", name, w.Code, w.Body)
		}
	}
}
