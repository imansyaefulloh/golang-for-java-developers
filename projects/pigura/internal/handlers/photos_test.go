package handlers

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/pigura/internal/photos"
)

// withPhotos gives the app a folder with these files. Each one contains its own name.
func withPhotos(t *testing.T, app App, names ...string) App {
	t.Helper()
	app.Photos = photos.Store{Dir: t.TempDir()}
	for _, name := range names {
		path := filepath.Join(app.Photos.Dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return app
}

func TestGalleryShowsItsPhotos(t *testing.T) {
	app := withPhotos(t, newApp(dewi), "1/boat (1).jpg", "1/harbor.png")
	nobody := post(app, "/sign-in", nil)
	body := open(app, "/galleries/1", nobody).Body.String()
	for _, want := range []string{`src="/galleries/1/photos/boat%20%281%29.jpg" alt="Photo 1"`, `src="/galleries/1/photos/harbor.png" alt="Photo 2"`} {
		if !strings.Contains(body, want) {
			t.Errorf("no %s in %q", want, body)
		}
	}
}

func TestShowPhoto(t *testing.T) {
	app := withPhotos(t, newApp(dewi, budi), "1/boat (1).jpg", "1/100%.png", "1/notes.txt", "2/cake.webp")
	owner, other, nobody := signIn(t, app, "dewi@mail.example"), signIn(t, app, "budi@mail.example"), post(app, "/sign-in", nil)
	tests := []struct {
		who          *httptest.ResponseRecorder
		path         string
		status       int
		kind, copies string
	}{
		{nobody, "/galleries/1/photos/boat%20%281%29.jpg", http.StatusOK, "image/jpeg", "no-cache"},
		{nobody, "/galleries/1/photos/boat%20(1).jpg", http.StatusOK, "image/jpeg", "no-cache"},
		{nobody, "/galleries/1/photos/100%25.png", http.StatusOK, "image/png", "no-cache"},
		{owner, "/galleries/2/photos/cake.webp", http.StatusOK, "image/webp", "no-store"},
		{other, "/galleries/2/photos/cake.webp", http.StatusNotFound, "", ""},
		{nobody, "/galleries/2/photos/cake.webp", http.StatusNotFound, "", ""},
		{nobody, "/galleries/1/photos/notes.txt", http.StatusNotFound, "", ""},
		{nobody, "/galleries/1/photos/nope.jpg", http.StatusNotFound, "", ""},
		{nobody, "/galleries/9/photos/nope.jpg", http.StatusNotFound, "", ""},
		{nobody, "/galleries/1/photos/a%00.jpg", http.StatusNotFound, "", ""},
	}
	for _, tt := range tests {
		w := open(app, tt.path, tt.who)
		if w.Code != tt.status {
			t.Errorf("%s: got %d, want %d", tt.path, w.Code, tt.status)
		}
		if tt.status != http.StatusOK {
			continue
		}
		h := w.Header()
		if h.Get("Content-Type") != tt.kind || h.Get("Cache-Control") != tt.copies || h.Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: header %v", tt.path, h)
		}
	}
}

func TestPublicGalleryIsNoWayToAPrivateOne(t *testing.T) {
	app := withPhotos(t, newApp(dewi), "1/boat.jpg", "2/cake.jpg")
	nobody := post(app, "/sign-in", nil)
	for _, name := range []string{"..%2F2%2Fcake.jpg", "%2E%2E%2F2%2Fcake.jpg", "..%5C2%5Ccake.jpg"} {
		if w := open(app, "/galleries/1/photos/"+name, nobody); w.Code != http.StatusNotFound {
			t.Errorf("%s: got %d %q", name, w.Code, w.Body)
		}
	}
}

func TestDeleteAPhoto(t *testing.T) {
	app := withPhotos(t, newApp(dewi, budi), "1/boat.jpg", "1/sea.jpg", "2/cake.jpg")
	owner, other := signIn(t, app, "dewi@mail.example"), signIn(t, app, "budi@mail.example")
	tests := []struct {
		who    *httptest.ResponseRecorder
		path   string
		status int
	}{
		{other, "/galleries/1/photos/boat.jpg/delete", http.StatusNotFound},
		{owner, "/galleries/1/photos/..%2F2%2Fcake.jpg/delete", http.StatusNotFound},
		{owner, "/galleries/1/photos/a%00.jpg/delete", http.StatusNotFound},
		{owner, "/galleries/1/photos/boat.jpg/delete", http.StatusSeeOther},
		{owner, "/galleries/1/photos/boat.jpg/delete", http.StatusNotFound},
	}
	for _, tt := range tests {
		if w := submit(app, tt.path, nil, tt.who); w.Code != tt.status {
			t.Errorf("%s: got %d, want %d", tt.path, w.Code, tt.status)
		}
	}
	for id, want := range map[int64]string{1: "sea.jpg", 2: "cake.jpg"} {
		if left, err := app.Photos.List(id); len(left) != 1 || left[0].Name != want || err != nil {
			t.Errorf("gallery %d has %v and error %v", id, left, err)
		}
	}
}
