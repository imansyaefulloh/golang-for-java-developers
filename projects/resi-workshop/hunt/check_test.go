package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestHunts checks that every hunt of the course can be solved.
func TestHunts(t *testing.T) {
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	w := workshop{root: root, limit: 10 * time.Second}
	if err := w.checkFolders(); err != nil {
		t.Error(err)
	}
	names, err := w.names()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if name == "15-database" && os.Getenv("TEST_DATABASE_URL") == "" {
				t.Skip("TEST_DATABASE_URL is the address of a database for this hunt")
			}
			if err := w.check(t.Context(), name); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestCheck(t *testing.T) {
	const (
		bugs     = "bugs/01-price/"
		solution = "_solutions/01-price/price_test.go"
	)
	tests := []struct {
		name   string
		change func(t *testing.T, root string)
		want   string // in the error, or empty for a good hunt
	}{
		{"a good hunt", func(*testing.T, string) {}, ""},
		{"tests of a reader", func(t *testing.T, root string) {
			write(t, root, "hunts/01-price/price_test.go", "package price\n\nthis doesn't compile\n")
		}, ""},
		{"no solution", func(t *testing.T, root string) { remove(t, root, solution) }, "there are no tests in _solutions/01-price"},
		{"no harmless change", func(t *testing.T, root string) { remove(t, root, bugs+"harmless") }, "no harmless change"},
		{"two bugs", func(t *testing.T, root string) { remove(t, root, bugs+"3") }, "2 bugs, want 3 to 5"},
		{"six bugs", func(t *testing.T, root string) {
			for _, number := range []string{"4", "5", "6"} {
				copyBug(t, root, number)
			}
		}, "6 bugs, want 3 to 5"},
		{"a missing number", func(t *testing.T, root string) {
			copyBug(t, root, "5")
		}, "no bug 4"},
		{"a folder that isn't a bug", func(t *testing.T, root string) { copyBug(t, root, "four") }, `"four"`},
		{"no hint", func(t *testing.T, root string) { remove(t, root, bugs+"2/hint.txt") }, "bug 2 has no hint"},
		{"an empty hint", func(t *testing.T, root string) { write(t, root, bugs+"2/hint.txt", "\n") }, "bug 2 has no hint"},
		{"a bug that the solution misses", func(t *testing.T, root string) {
			code, err := os.ReadFile(filepath.Join(root, "hunts/01-price/price.go"))
			if err != nil {
				t.Fatal(err)
			}
			write(t, root, bugs+"2/price.go", string(code))
		}, "the solution finds 2 of 3 bugs"},
		{"a solution that is wrong", func(t *testing.T, root string) {
			write(t, root, solution, "package price\n\nimport \"testing\"\n\nfunc TestOf(t *testing.T) { t.Error(\"no\") }\n")
		}, "your tests fail for the correct code"},
		{"a bug that doesn't compile", func(t *testing.T, root string) {
			write(t, root, bugs+"1/price.go", "package price\n\nfunc Of(grams int) int { return unknown }\n")
		}, "undefined: unknown"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			w := newWorkshop(t, "")
			test.change(t, w.root)
			err := w.check(t.Context(), "01-price")
			if test.want == "" {
				if err != nil {
					t.Errorf("error %v, want none", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("error %v, want %q", err, test.want)
			}
		})
	}
}

func TestCheckFolders(t *testing.T) {
	tests := []struct{ name, folder, want string }{
		{"bugs without a hunt", "bugs/03-none", "bugs/03-none has no hunt"},
		{"a solution without a hunt", "_solutions/03-none", "_solutions/03-none has no hunt"},
		{"a number that is used twice", "hunts/01-weight", "two hunts have the number 1"},
		{"a hunt without a number", "hunts/weight", `"weight" doesn't start with a number`},
		{"good folders", "", ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			w := newWorkshop(t, "")
			if test.folder != "" {
				if err := os.Mkdir(filepath.Join(w.root, test.folder), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			err := w.checkFolders()
			if test.want == "" && err != nil || test.want != "" && (err == nil || !strings.Contains(err.Error(), test.want)) {
				t.Errorf("error %v, want %q", err, test.want)
			}
		})
	}
}

func write(t *testing.T, root, path, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, path), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func remove(t *testing.T, root, path string) {
	t.Helper()
	if err := os.RemoveAll(filepath.Join(root, path)); err != nil {
		t.Fatal(err)
	}
}

// copyBug adds a copy of bug 1 under another name.
func copyBug(t *testing.T, root, name string) {
	t.Helper()
	bugs := filepath.Join(root, "bugs/01-price")
	if err := os.CopyFS(filepath.Join(bugs, name), os.DirFS(filepath.Join(bugs, "1"))); err != nil {
		t.Fatal(err)
	}
}
