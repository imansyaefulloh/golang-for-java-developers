package handlers

import (
	"net/http"
	"net/url"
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
	return App{DB: db, Users: models.Users{DB: db}}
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
	if w := post(app, "/sign-in", form); w.Code != http.StatusSeeOther {
		t.Errorf("sign in: got %d %q", w.Code, w.Body)
	}
	if w := post(app, "/sign-up", form); w.Code != http.StatusInternalServerError {
		t.Errorf("the same address again: got %d", w.Code)
	}
}
