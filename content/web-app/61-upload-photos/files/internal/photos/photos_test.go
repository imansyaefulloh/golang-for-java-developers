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

func TestSave(t *testing.T) {
	store := newStore(t)
	var names []string
	for _, content := range []string{"one", "two"} {
		name, err := store.Save(7, "../../Boat.JPG", strings.NewReader(content))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(name, "Boat") || filepath.Ext(name) != ".jpg" {
			t.Errorf("the name is %q", name)
		}
		names = append(names, name)
	}
	photos, err := store.List(7)
	if err != nil || len(photos) != 2 || photos[0].Name != names[0] || photos[1].Name != names[1] {
		t.Errorf("saved %q, found %v and error %v", names, photos, err)
	}
	if content, err := os.ReadFile(filepath.Join(store.Dir, "7", names[1])); string(content) != "two" || err != nil {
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
		file    string
		content io.Reader
		want    error
	}{
		{"not a photo", "notes.txt", strings.NewReader("text"), ErrType},
		{"too big", "boat.jpg", zeros{}, ErrTooBig},
		{"interrupted", "boat.jpg", broken{strings.NewReader("half")}, io.ErrUnexpectedEOF},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newStore(t, "1/a.jpg")
			if name, err := store.Save(1, tt.file, tt.content); !errors.Is(err, tt.want) {
				t.Errorf("saved %q, error %v", name, err)
			}
			files, err := os.ReadDir(filepath.Join(store.Dir, "1"))
			if err != nil || len(files) != 1 {
				t.Errorf("the folder has %v and error %v", files, err)
			}
		})
	}
	exact := io.LimitReader(zeros{}, MaxSize)
	if _, err := newStore(t).Save(1, "boat.jpg", exact); err != nil {
		t.Errorf("the largest photo: %v", err)
	}
}

func TestDelete(t *testing.T) {
	store := newStore(t, "1/a.jpg", "1/b.jpg", "1/notes.txt", "2/c.jpg")
	if err := store.Delete(1, "a.jpg"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.jpg", "../2/c.jpg", "notes.txt", ""} {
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
