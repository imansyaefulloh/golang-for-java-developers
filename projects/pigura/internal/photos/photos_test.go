package photos

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newStore returns a store with these files. Each one contains its own name.
func newStore(t *testing.T, names ...string) Store {
	t.Helper()
	dir := t.TempDir()
	for _, name := range names {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return Store{dir}
}

func TestList(t *testing.T) {
	store := newStore(t, "1/b.PNG", "1/a (1).jpg", "1/notes.txt", "2/c.webp")
	photos, err := store.List(1)
	if err != nil || len(photos) != 2 || photos[0] != (Photo{"a (1).jpg", 1}) || photos[1] != (Photo{"b.PNG", 2}) {
		t.Errorf("found %v and error %v", photos, err)
	}
	if got := photos[0].Path(); got != "a%20%281%29.jpg" {
		t.Errorf("the path is %q", got)
	}
	if photos, err := store.List(3); photos != nil || err != nil {
		t.Errorf("a gallery without photos has %v and error %v", photos, err)
	}
}

func TestOpen(t *testing.T) {
	store := newStore(t, "1/a.jpg", "1/notes.txt")
	file, err := store.Open(1, "a.jpg")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if content, err := io.ReadAll(file); string(content) != "1/a.jpg" || err != nil {
		t.Errorf("read %q and error %v", content, err)
	}
	for _, name := range []string{"b.jpg", "notes.txt", "", "a\x00.jpg", strings.Repeat("a", 252) + ".jpg"} {
		if _, err := store.Open(1, name); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%q: error %v", name, err)
		}
	}
}

func TestNamesCannotLeaveTheFolder(t *testing.T) {
	store := newStore(t, "1/a.jpg", "2/private.jpg", "outside.jpg")
	for _, name := range []string{"../2/private.jpg", "../outside.jpg", "./a.jpg", "x/../a.jpg", filepath.Join(store.Dir, "2/private.jpg")} {
		if file, err := store.Open(1, name); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s: error %v", name, err)
			file.Close()
		}
	}
	if err := os.Symlink("../2/private.jpg", filepath.Join(store.Dir, "1/link.jpg")); err != nil {
		t.Skip("this system has no links: ", err)
	}
	if file, err := store.Open(1, "link.jpg"); err == nil {
		file.Close()
		t.Error("a link leads out of the folder")
	}
}

// The first bytes tell what a file is.
const (
	jpeg = "\xff\xd8\xff\xe0"
	png  = "\x89PNG\r\n\x1a\n"
	gif  = "GIF89a"
	webp = "RIFF\x00\x00\x00\x00WEBPVP8 "
)

func TestContentDecides(t *testing.T) {
	tests := []struct{ name, content, ending string }{
		{"JPEG", jpeg, ".jpg"},
		{"PNG", png, ".png"},
		{"GIF", gif, ".gif"},
		{"WebP", webp, ".webp"},
		{"a page", "<!doctype html><script>alert(1)</script>", ""},
		{"a drawing with a script", `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`, ""},
		{"another picture", "BM", ""},
		{"nothing", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, err := newStore(t).Save(1, strings.NewReader(tt.content))
			if filepath.Ext(name) != tt.ending || errors.Is(err, ErrType) != (tt.ending == "") {
				t.Errorf("got %q and error %v", name, err)
			}
		})
	}
}

func TestSave(t *testing.T) {
	store := newStore(t)
	var names []string
	for _, content := range []string{gif + "one", jpeg + "two" + strings.Repeat("0", 1000)} {
		name, err := store.Save(7, strings.NewReader(content))
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	photos, err := store.List(7)
	if err != nil || len(photos) != 2 || photos[0].Name != names[0] || photos[1].Name != names[1] {
		t.Errorf("saved %q, found %v and error %v", names, photos, err)
	}
	if content, err := os.ReadFile(filepath.Join(store.Dir, "7", names[1])); string(content) != jpeg+"two"+strings.Repeat("0", 1000) || err != nil {
		t.Errorf("read %q and error %v", content, err)
	}
}

// broken fails after a few bytes.
type broken struct{ io.Reader }

func (b broken) Read(p []byte) (int, error) {
	n, err := b.Reader.Read(p)
	if err == io.EOF {
		err = io.ErrUnexpectedEOF
	}
	return n, err
}

// zeros never ends.
type zeros struct{}

func (zeros) Read(p []byte) (int, error) { return len(p), nil }

func TestSaveFails(t *testing.T) {
	tests := []struct {
		name    string
		content io.Reader
		want    error
	}{
		{"not a photo", strings.NewReader("text"), ErrType},
		{"too big", io.MultiReader(strings.NewReader(jpeg), zeros{}), ErrTooBig},
		{"interrupted", broken{strings.NewReader(jpeg + strings.Repeat("0", 1000))}, io.ErrUnexpectedEOF},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newStore(t, "1/a.jpg")
			if name, err := store.Save(1, tt.content); !errors.Is(err, tt.want) {
				t.Errorf("saved %q, error %v", name, err)
			}
			files, err := os.ReadDir(filepath.Join(store.Dir, "1"))
			if err != nil || len(files) != 1 {
				t.Errorf("the folder has %v and error %v", files, err)
			}
		})
	}
	exact := io.LimitReader(io.MultiReader(strings.NewReader(jpeg), zeros{}), MaxSize)
	if _, err := newStore(t).Save(1, exact); err != nil {
		t.Errorf("the largest photo: %v", err)
	}
}

func TestDelete(t *testing.T) {
	store := newStore(t, "1/a.jpg", "1/b.jpg", "1/notes.txt", "2/c.jpg")
	if err := store.Delete(1, "a.jpg"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.jpg", "../2/c.jpg", "notes.txt", "", "a\x00.jpg", strings.Repeat("a", 252) + ".jpg"} {
		if err := store.Delete(1, name); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%q: error %v", name, err)
		}
	}
	for _, name := range []string{"1/b.jpg", "1/notes.txt", "2/c.jpg"} {
		if _, err := os.Stat(filepath.Join(store.Dir, name)); err != nil {
			t.Error(err)
		}
	}
}

func TestDeleteAll(t *testing.T) {
	store := newStore(t, "1/a.jpg", "1/b.jpg", "2/c.jpg")
	for range 2 {
		if err := store.DeleteAll(1); err != nil {
			t.Fatal(err)
		}
	}
	files, err := os.ReadDir(store.Dir)
	if err != nil || len(files) != 1 || files[0].Name() != "2" {
		t.Errorf("the folder has %v and error %v", files, err)
	}
}
