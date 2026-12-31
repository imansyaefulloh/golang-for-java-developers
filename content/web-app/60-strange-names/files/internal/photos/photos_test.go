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
