package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"testing"

	"example.com/pigura/internal/download"
	"example.com/pigura/internal/photos"
)

const gif = "GIF89a and so on"

// theWeb starts a server with a photo and other files.
func theWeb(t *testing.T) *httptest.Server {
	t.Helper()
	files := map[string]string{"/boat.gif": gif, "/page.gif": "<!doctype html>", "/huge.gif": gif + strings.Repeat("a", photos.MaxSize)}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		file, ok := files[r.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
		}
		_, _ = w.Write([]byte(file))
	}))
	t.Cleanup(server.Close)
	return server
}

// withDownloads lets the app download from this computer, which is forbidden otherwise.
func withDownloads(app App) App {
	app.Downloads = download.New(func(netip.AddrPort) bool { return true })
	return app
}

func TestImportAPhoto(t *testing.T) {
	app, web := withDownloads(withPhotos(t, newApp(dewi, budi))), theWeb(t)
	owner, other := signIn(t, app, "dewi@mail.example"), signIn(t, app, "budi@mail.example")
	tests := []struct {
		who     *httptest.ResponseRecorder
		address string
		status  int
		problem string
	}{
		{owner, " " + web.URL + "/boat.gif ", http.StatusSeeOther, ""},
		{other, web.URL + "/boat.gif", http.StatusNotFound, ""},
		{owner, web.URL + "/page.gif", http.StatusUnprocessableEntity, "/page.gif” isn&#39;t a photo."},
		{owner, web.URL + "/huge.gif", http.StatusUnprocessableEntity, "/huge.gif” is larger than 20 MB."},
		{owner, web.URL + "/nope.gif", http.StatusUnprocessableEntity, "We can&#39;t load"},
		{owner, "file:///etc/passwd", http.StatusUnprocessableEntity, `value="file:///etc/passwd"`},
	}
	for _, tt := range tests {
		w := submit(app, "/galleries/1/import", url.Values{"address": {tt.address}}, tt.who)
		if w.Code != tt.status || !strings.Contains(w.Body.String(), tt.problem) {
			t.Errorf("%s: got %d %q", tt.address, w.Code, w.Body)
		}
	}
	saved, err := app.Photos.List(1)
	if err != nil || len(saved) != 1 {
		t.Fatalf("saved %v, error %v", saved, err)
	}
	if body := open(app, "/galleries/1/photos/"+saved[0].Path(), owner).Body.String(); body != gif {
		t.Errorf("the photo is %q", body)
	}
}

func TestImportNothingFromOurNetwork(t *testing.T) {
	app, web := withPhotos(t, newApp(dewi)), theWeb(t)
	app.Downloads = download.New(download.Public)
	w := submit(app, "/galleries/1/import", url.Values{"address": {web.URL + "/boat.gif"}}, signIn(t, app, "dewi@mail.example"))
	if body := w.Body.String(); w.Code != http.StatusUnprocessableEntity || !strings.Contains(body, "We can&#39;t load") || strings.Contains(body, "not allowed") {
		t.Errorf("got %d %q", w.Code, body)
	}
}

func TestImportWithoutAFolder(t *testing.T) {
	app, web := withDownloads(newApp(dewi)), theWeb(t)
	file := t.TempDir() + "/file"
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	app.Photos = photos.Store{Dir: file}
	w := submit(app, "/galleries/1/import", url.Values{"address": {web.URL + "/boat.gif"}}, signIn(t, app, "dewi@mail.example"))
	if w.Code != http.StatusInternalServerError {
		t.Errorf("got %d %q", w.Code, w.Body)
	}
}
