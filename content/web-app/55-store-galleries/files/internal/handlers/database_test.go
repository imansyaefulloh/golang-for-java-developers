package handlers

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"example.com/pigura/internal/models"
	"example.com/pigura/internal/testdb"
)

// newRealApp returns an app with an empty database.
func newRealApp(t *testing.T) App {
	t.Helper()
	db, err := models.Open(t.Context(), testdb.Address(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	return App{DB: db, Users: models.Users{DB: db}, Sessions: models.Sessions{DB: db}, Galleries: models.Galleries{DB: db}}
}

func TestSignUpReachesTheDatabase(t *testing.T) {
	app := newRealApp(t)
	form := url.Values{"email": {"Dewi@Mail.example"}, "password": {"correct horse"}}
	if w := post(app, "/sign-up", form); w.Code != http.StatusSeeOther {
		t.Fatalf("got %d %q", w.Code, w.Body)
	}
	if user, err := app.Users.(models.Users).ByEmail(t.Context(), "dewi@mail.example"); err != nil {
		t.Errorf("found %+v and error %v", user, err)
	}
	signedIn := post(app, "/sign-in", form)
	if body := open(app, "/", signedIn).Body.String(); !strings.Contains(body, "You are signed in as dewi@mail.example.") {
		t.Errorf("signing in answered %d, and the home page is %q", signedIn.Code, body)
	}
	if w := post(app, "/sign-up", form); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("the same address again: got %d", w.Code)
	}
}
