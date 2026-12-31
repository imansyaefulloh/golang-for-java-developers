package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"example.com/pigura/internal/models"
)

var budi = fakeUser{models.User{ID: 2, Email: "budi@mail.example"}, "correct horse"}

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
		"list":   open(app, "/galleries", signedIn),
		"mine":   open(app, "/account/galleries", signedIn),
		"show":   open(app, "/galleries/1", signedIn),
		"edit":   open(app, "/galleries/1/edit", signedIn),
		"create": submit(app, "/galleries", form, signedIn),
		"delete": submit(app, "/galleries/1/delete", nil, signedIn),
		"update": submit(app, "/galleries/1", form, signedIn),
	} {
		if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "10.0.0.7") {
			t.Errorf("%s: got %d %q", name, w.Code, w.Body)
		}
	}
}

func TestWhoSeesAGallery(t *testing.T) {
	app := newApp(dewi, budi)
	owner, other, nobody := signIn(t, app, "dewi@mail.example"), signIn(t, app, "budi@mail.example"), post(app, "/sign-in", nil)
	tests := []struct {
		name   string
		who    *httptest.ResponseRecorder
		path   string
		status int
	}{
		{"owner", owner, "/galleries/2", http.StatusOK},
		{"other user", other, "/galleries/2", http.StatusNotFound},
		{"stranger", nobody, "/galleries/2", http.StatusNotFound},
		{"other user", other, "/galleries/1", http.StatusOK},
		{"stranger", nobody, "/galleries/1", http.StatusOK},
	}
	for _, tt := range tests {
		w := open(app, tt.path, tt.who)
		if w.Code != tt.status {
			t.Errorf("%s: %s: got %d, want %d", tt.name, tt.path, w.Code, tt.status)
		}
		if mine := strings.Contains(w.Body.String(), "/edit"); mine != (tt.name == "owner") {
			t.Errorf("%s: %s has a link for editing: %t", tt.name, tt.path, mine)
		}
	}
	if body := open(app, "/galleries", owner).Body.String(); strings.Contains(body, "Birthday") {
		t.Errorf("a private gallery is in the public list: %q", body)
	}
	if body := open(app, "/account/galleries", owner).Body.String(); !strings.Contains(body, "Birthday") || !strings.Contains(body, "A day at the sea") {
		t.Errorf("the owner's list is %q", body)
	}
	if body := open(app, "/account/galleries", other).Body.String(); !strings.Contains(body, "You have no galleries yet.") {
		t.Errorf("the other user's list is %q", body)
	}
}

func TestPublish(t *testing.T) {
	app := newApp(dewi)
	owner, nobody := signIn(t, app, "dewi@mail.example"), post(app, "/sign-in", nil)
	for _, tt := range []struct {
		form   url.Values
		status int
	}{
		{url.Values{"title": {"Birthday"}, "published": {"yes"}}, http.StatusOK},
		{url.Values{"title": {"Birthday"}}, http.StatusNotFound},
	} {
		submit(app, "/galleries/2", tt.form, owner)
		if w := open(app, "/galleries/2", nobody); w.Code != tt.status {
			t.Errorf("after %v: strangers get %d, want %d", tt.form, w.Code, tt.status)
		}
	}
}

func TestOnlyTheOwnerChangesAGallery(t *testing.T) {
	app := newApp(dewi, budi)
	other := signIn(t, app, "budi@mail.example")
	for _, id := range []string{"1", "2"} { // Also a published gallery belongs to somebody.
		for name, w := range map[string]*httptest.ResponseRecorder{
			"edit":   open(app, "/galleries/"+id+"/edit", other),
			"update": submit(app, "/galleries/"+id, url.Values{"title": {"Budi was here"}, "published": {"yes"}}, other),
			"ask":    open(app, "/galleries/"+id+"/delete", other),
			"delete": submit(app, "/galleries/"+id+"/delete", nil, other),
		} {
			if w.Code != http.StatusNotFound || strings.Contains(w.Body.String(), "Birthday") {
				t.Errorf("%s %s: got %d %q", name, id, w.Code, w.Body)
			}
		}
	}
	if all := app.Galleries.(*fakeGalleries).all; len(all) != 2 || all[0].Title != "A day at the sea" || all[1].Title != "Birthday" || all[1].Published {
		t.Errorf("the galleries are %+v", all)
	}
}

func TestDeleteAGallery(t *testing.T) {
	app := withPhotos(t, newApp(dewi), "1/boat.jpg", "2/cake.jpg")
	owner := signIn(t, app, "dewi@mail.example")
	if w := open(app, "/galleries/2/delete", owner); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Delete “Birthday”?") {
		t.Errorf("got %d %q", w.Code, w.Body)
	}
	if w := open(app, "/galleries/2", owner); w.Code != http.StatusOK {
		t.Errorf("asking has deleted the gallery: got %d", w.Code)
	}
	if to := submit(app, "/galleries/2/delete", nil, owner).Header().Get("Location"); to != "/account/galleries" {
		t.Errorf("sent to %q", to)
	}
	if w := open(app, "/galleries/2", owner); w.Code != http.StatusNotFound {
		t.Errorf("the gallery still exists: got %d", w.Code)
	}
	for id, want := range map[int64]int{1: 1, 2: 0} {
		if left, err := app.Photos.List(id); len(left) != want || err != nil {
			t.Errorf("gallery %d has %v and error %v", id, left, err)
		}
	}
}
