package main

import (
	"context"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// newWorkshop copies the workshop in testdata, and writes the tests of a reader into its first hunt.
func newWorkshop(t *testing.T, tests string) workshop {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("testdata/workshop")); err != nil {
		t.Fatal(err)
	}
	if tests != "" {
		source := "package price\n\nimport \"testing\"\n\n" + tests
		if err := os.WriteFile(filepath.Join(root, "hunts/01-price/price_test.go"), []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return workshop{root: root, limit: 3 * time.Second}
}

const goodTests = `
func TestOf(t *testing.T) {
	for name, c := range map[string]struct{ grams, want int }{
		"limit": {500, 3},
		"above": {501, 7},
	} {
		t.Run(name, func(t *testing.T) {
			if got := Of(c.grams); got != c.want {
				t.Errorf("Of(%d) = %d, want %d", c.grams, got, c.want)
			}
		})
	}
}

func TestNoWeight(t *testing.T) {
	if got := Of(0); got != 0 {
		t.Errorf("Of(0) = %d, want 0", got)
	}
}

func TestNegative(t *testing.T) {
	if got := Of(-1); got != 0 {
		t.Errorf("Of(-1) = %d, want 0", got)
	}
}
`

func TestHunt(t *testing.T) {
	tests := []struct {
		name, tests string
		found       int
		want        []string
	}{
		{
			"all bugs", goodTests, 3,
			[]string{
				"The correct code     your tests pass\n",
				"A harmless change    your tests pass\n",
				"Bug 1                found by TestOf/limit\n",
				"Bug 2                found by TestNoWeight\n",
				"Bug 3                found by TestNoWeight, which took too long\n",
				"\n3 of 3 bugs found\n",
			},
		},
		{
			"missed bugs", "func TestOf(t *testing.T) {\n\tif Of(0) != 0 {\n\t\tt.Error(\"not free\")\n\t}\n}\n", 2,
			[]string{
				"Bug 1                not found. Hint: Try the limit itself.\n",
				"Bug 2                found by TestOf\n",
				"\n2 of 3 bugs found\n",
			},
		},
		{
			"output that looks like a result",
			"func TestOf(t *testing.T) {\n\tprintln(\"--- FAIL: TestFake (0.00s)\")\n\tif Of(500) != 3 {\n\t\tt.Error(\"wrong\")\n\t}\n}\n", 1,
			[]string{"Bug 1                found by TestOf\n"},
		},
		{
			"an example", "func ExampleOf() {\n\tprint()\n\tif Of(500) != 3 {\n\t\tpanic(\"wrong\")\n\t}\n\t// Output:\n}\n\nvar _ testing.TB\n", 1,
			[]string{"Bug 1                found by ExampleOf\n"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			var out strings.Builder
			found, bugs, err := newWorkshop(t, test.tests).hunt(t.Context(), 1, &out)
			if err != nil || found != test.found || bugs != 3 {
				t.Errorf("found %d of %d bugs, error %v; want %d of 3", found, bugs, err, test.found)
			}
			for _, want := range test.want {
				if !strings.Contains(out.String(), want) {
					t.Errorf("no line %q in:\n%s", want, out.String())
				}
			}
		})
	}
}

func TestEndlessLoop(t *testing.T) {
	t.Parallel()
	w := newWorkshop(t, "func TestZero(t *testing.T) { Of(1) }\n\nfunc TestLoop(t *testing.T) { Of(-1) }\n")
	w.limit = time.Second
	var out strings.Builder
	if _, _, err := w.hunt(t.Context(), 1, &out); err != nil {
		t.Fatal(err)
	}
	if want := "Bug 3                found by TestLoop, which took too long\n"; !strings.Contains(out.String(), want) {
		t.Errorf("no line %q in:\n%s", want, out.String())
	}
}

// Nothing about the bugs may appear when a hunt stops early.
func TestHuntStops(t *testing.T) {
	tests := []struct {
		name, tests string
		number      int
		want        string // in the error
		output      string
	}{
		{"wrong tests", "func TestOf(t *testing.T) {\n\tif got := Of(500); got != 4 {\n\t\tt.Errorf(\"Of(500) = %d, want 4\", got)\n\t}\n}\n", 1, "your tests fail for the correct code", "Of(500) = 3, want 4"},
		{"tests that don't compile", "func TestOf(t *testing.T) { unknown() }\n", 1, "your tests don't compile", "undefined: unknown"},
		{"no test file", "", 1, "there are no tests", ""},
		{"no test function", "func helper(t *testing.T) {}\n", 1, "there are no tests", ""},
		{"a skipped test", goodTests + "\nfunc TestLater(t *testing.T) { t.Skip(\"no database\") }\n", 1, "TestLater was skipped", "no database"},
		{"a test that is skipped only with a bug", "func TestOf(t *testing.T) {\n\tif Of(500) != 3 {\n\t\tt.Skip(\"odd\")\n\t}\n}\n", 1, "TestOf was skipped", "odd"},
		{"tests of the inside", "func TestClass(t *testing.T) { class(1) }\n", 1, "your tests use something that isn't in every version", "undefined: class"},
		{"a bug that doesn't compile", "", 2, "mistake in this hunt", "undefined: unknown"},
		{"an unknown hunt", "", 7, "there is no hunt 7", ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			var out strings.Builder
			_, _, err := newWorkshop(t, test.tests).hunt(t.Context(), test.number, &out)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("error %v, want %q", err, test.want)
			}
			if !strings.Contains(out.String(), test.output) {
				t.Errorf("no %q in:\n%s", test.output, out.String())
			}
			if strings.Contains(out.String(), "found") {
				t.Errorf("the output mentions found bugs:\n%s", out.String())
			}
		})
	}
}

func TestHarmlessChangeFails(t *testing.T) {
	t.Parallel()
	w := newWorkshop(t, goodTests)
	path := filepath.Join(w.root, "bugs/01-price/harmless/table.go")
	code, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(code), "return 7", "return 8", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	_, _, err = w.hunt(t.Context(), 1, &out)
	if err == nil || !strings.Contains(err.Error(), "how the code works") {
		t.Errorf("error %v, want one about how the code works", err)
	}
	if !strings.Contains(out.String(), "A harmless change    your tests fail\n") || strings.Contains(out.String(), "Bug 1") {
		t.Errorf("want a hunt that stops at the harmless change:\n%s", out.String())
	}
}

// On macOS, temporary folders are behind a link. The versions must be used there, too.
func TestLinkedFolder(t *testing.T) {
	t.Parallel()
	w := newWorkshop(t, goodTests)
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(w.root, link); err != nil {
		t.Skip("no links here:", err)
	}
	w.root = link
	if found, _, err := w.hunt(t.Context(), 1, &strings.Builder{}); err != nil || found != 3 {
		t.Errorf("found %d bugs, error %v; want 3", found, err)
	}
}

func TestFilesStayTheSame(t *testing.T) {
	t.Run("after a hunt", func(t *testing.T) {
		t.Parallel()
		w := newWorkshop(t, goodTests)
		before := files(t, w.root)
		if _, _, err := w.hunt(t.Context(), 1, &strings.Builder{}); err != nil {
			t.Fatal(err)
		}
		if !maps.Equal(files(t, w.root), before) {
			t.Error("the hunt changed files")
		}
	})
	t.Run("after an interrupted hunt", func(t *testing.T) {
		t.Parallel()
		w := newWorkshop(t, "func TestLoop(t *testing.T) { Of(-1) }\n")
		before := files(t, w.root)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		// Bug 3 never ends, so the hunt is still busy when its label appears.
		out := writerFunc(func(p []byte) (int, error) {
			if strings.Contains(string(p), "Bug 3") {
				time.AfterFunc(time.Second, cancel)
			}
			return len(p), nil
		})
		start := time.Now()
		w.limit = time.Minute
		if _, _, err := w.hunt(ctx, 1, out); err == nil {
			t.Error("no error, want one about the interruption")
		}
		if time.Since(start) > 30*time.Second {
			t.Error("the hunt went on after the interruption")
		}
		if !maps.Equal(files(t, w.root), before) {
			t.Error("the hunt changed files")
		}
	})
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

// files returns the contents of all files in a folder.
func files(t *testing.T, root string) map[string]string {
	t.Helper()
	all := map[string]string{}
	err := fs.WalkDir(os.DirFS(root), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := os.ReadFile(filepath.Join(root, path))
		all[path] = string(content)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return all
}
