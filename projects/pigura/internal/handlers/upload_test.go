package handlers

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// upload sends files as a browser does. Each file is a name and its content.
func upload(t *testing.T, app App, path string, before *httptest.ResponseRecorder, files ...[2]string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for _, file := range files {
		part, err := form.CreateFormFile("photos", file[0])
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(part, file[1]); err != nil {
			t.Fatal(err)
		}
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	return uploadBody(app, path, before, &body, form.FormDataContentType())
}

func uploadBody(app App, path string, before *httptest.ResponseRecorder, body io.Reader, contentType string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", path, body)
	r.Header.Set("Content-Type", contentType)
	for _, cookie := range before.Result().Cookies() {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	app.Routes().ServeHTTP(w, r)
	return w
}

const jpeg = "\xff\xd8\xff\xe0 a photo"

func TestUpload(t *testing.T) {
	app := withPhotos(t, newApp(dewi))
	owner := signIn(t, app, "dewi@mail.example")
	w := upload(t, app, "/galleries/2/photos", owner, [2]string{"../../cake.JPG", jpeg}, [2]string{"cake.JPG", jpeg + " 2"})
	if to := w.Header().Get("Location"); w.Code != http.StatusSeeOther || to != "/galleries/2/edit" {
		t.Fatalf("got %d to %q: %s", w.Code, to, w.Body)
	}
	saved, err := app.Photos.List(2)
	if err != nil || len(saved) != 2 {
		t.Fatalf("saved %v, error %v", saved, err)
	}
	if photo := open(app, "/galleries/2/photos/"+saved[1].Path(), owner); photo.Body.String() != jpeg+" 2" || photo.Header().Get("Content-Type") != "image/jpeg" {
		t.Errorf("got %d %q", photo.Code, photo.Body)
	}
	if body := open(app, "/galleries/2/edit", owner).Body.String(); strings.Count(body, "<img ") != 2 {
		t.Errorf("the page is %q", body)
	}
}

func TestUploadSavesAllOrNothing(t *testing.T) {
	good := [2]string{"cake.jpg", jpeg}
	tests := []struct {
		name  string
		files [][2]string
		want  string
	}{
		{"nothing", nil, "Choose at least one photo."},
		{"no file chosen", [][2]string{{"", ""}}, "Choose at least one photo."},
		{"text", [][2]string{good, {"<b>.txt", "text"}, good}, "“&lt;b&gt;.txt” isn&#39;t a photo."},
		{"a page with the name of a photo", [][2]string{{"boat.jpg", "<!doctype html><script>alert(1)</script>"}}, "“boat.jpg” isn&#39;t a photo."},
		{"too big", [][2]string{good, {"huge.jpg", jpeg + strings.Repeat("0", 20<<20)}}, "“huge.jpg” is larger than 20 MB."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := withPhotos(t, newApp(dewi))
			w := upload(t, app, "/galleries/2/photos", signIn(t, app, "dewi@mail.example"), tt.files...)
			if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), tt.want) {
				t.Errorf("got %d %q, want %q", w.Code, w.Body, tt.want)
			}
			if saved, err := app.Photos.List(2); len(saved) != 0 || err != nil {
				t.Errorf("saved %v, error %v", saved, err)
			}
		})
	}
}

func TestBrokenUploads(t *testing.T) {
	app := withPhotos(t, newApp(dewi))
	owner := signIn(t, app, "dewi@mail.example")
	start := "--x\r\nContent-Disposition: form-data; name=\"photos\"; filename=\"a.jpg\"\r\n\r\n" + jpeg
	endless := io.MultiReader(strings.NewReader(start+"\r\n--x\r\nContent-Disposition: form-data; name=\"other\"\r\n\r\n"), bytes.NewReader(make([]byte, maxUpload)))
	for name, tt := range map[string]struct {
		body   io.Reader
		kind   string
		status int
	}{
		"not a form":  {strings.NewReader("x"), "text/plain", http.StatusBadRequest},
		"interrupted": {strings.NewReader(start), "multipart/form-data; boundary=x", http.StatusBadRequest},
		"too much":    {endless, "multipart/form-data; boundary=x", http.StatusRequestEntityTooLarge},
	} {
		if w := uploadBody(app, "/galleries/2/photos", owner, tt.body, tt.kind); w.Code != tt.status {
			t.Errorf("%s: got %d %q, want %d", name, w.Code, w.Body, tt.status)
		}
		if saved, err := app.Photos.List(2); len(saved) != 0 || err != nil {
			t.Errorf("%s: saved %v, error %v", name, saved, err)
		}
	}
}

func TestOnlyTheOwnerUploads(t *testing.T) {
	app := withPhotos(t, newApp(dewi, budi))
	if w := upload(t, app, "/galleries/1/photos", signIn(t, app, "budi@mail.example"), [2]string{"a.jpg", jpeg}); w.Code != http.StatusNotFound {
		t.Errorf("got %d %q", w.Code, w.Body)
	}
	if saved, err := app.Photos.List(1); len(saved) != 0 || err != nil {
		t.Errorf("saved %v, error %v", saved, err)
	}
}
