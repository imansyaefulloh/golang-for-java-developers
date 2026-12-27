package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	goodGo   = "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"one\")\n\tfmt.Println(\"two\")\n}\n"
	goodJava = "public class Main { public static void main(String[] a) { System.out.println(\"one\\ntwo\"); } }\n"
)

// lesson writes a working lesson, with some files replaced.
func lesson(t *testing.T, changes map[string]string) string {
	t.Helper()
	files := map[string]string{
		"lesson.md":         "---\ntitle: x\n---\ntext",
		"go/main.go":        goodGo,
		"java/Main.java":    goodJava,
		"expected/go.txt":   "one\ntwo\n",
		"expected/java.txt": "one\ntwo\n",
	}
	for name, content := range changes {
		files[name] = content
	}
	folder := filepath.Join(t.TempDir(), "07-example")
	for name, content := range files {
		path := filepath.Join(folder, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return folder
}

func TestCheck(t *testing.T) {
	const varies = "---\ntitle: x\noutput: varies   # in any order\n---\ntext"
	for name, test := range map[string]struct {
		changes map[string]string
		want    []string // parts of the problems, none if the lesson is fine
	}{
		"a good lesson":             {nil, nil},
		"several files":             {map[string]string{"go/main.go": "package main\n\nimport \"program/shop\"\n\nfunc main() {\n\tshop.Open()\n}\n", "go/shop/shop.go": "package shop\n\nimport \"fmt\"\n\nfunc Open() {\n\tfmt.Println(\"one\\ntwo\")\n}\n"}, nil},
		"other output":              {map[string]string{"expected/go.txt": "one\nthree\n"}, []string{"go: line 2 of the output", `want "three"`, `got  "two"`}},
		"too little output":         {map[string]string{"expected/go.txt": "one\ntwo\nthree\n"}, []string{"go: line 3", `want "three"`, `got  ""`}},
		"another order":             {map[string]string{"expected/java.txt": "two\none\n"}, []string{"java: line 1"}},
		"another order, allowed":    {map[string]string{"expected/java.txt": "two\none\n", "lesson.md": varies}, nil},
		"a missing line, unordered": {map[string]string{"expected/go.txt": "two\nthree\none\n", "lesson.md": varies}, []string{`go: the output has no line "three"`}},
		"a line too many":           {map[string]string{"expected/go.txt": "two\n", "lesson.md": varies}, []string{`go: the output has an unexpected line "one"`}},
		"code that doesn't compile": {map[string]string{"go/main.go": "package main\n\nfunc main() {\n\tx := 1\n}\n"}, []string{"go: compile_error", "declared and not used"}},
		"a crash":                   {map[string]string{"java/Main.java": "public class Main { public static void main(String[] a) { throw new RuntimeException(\"oh no\"); } }"}, []string{"java: runtime_error", "oh no"}},
		"output about errors":       {map[string]string{"go/main.go": "package main\n\nfunc main() {\n\tprintln(\"hidden\")\n}\n", "expected/go.txt": ""}, []string{"go: printed errors", "hidden"}},
		"code without gofmt":        {map[string]string{"go/main.go": strings.ReplaceAll(goodGo, "\t", "  ")}, []string{"go/main.go isn't formatted with gofmt"}},
		"a file the runner refuses": {map[string]string{"java/main-2.java": "x"}, []string{"java:", "main-2.java"}},
	} {
		t.Run(name, func(t *testing.T) {
			problems, err := check(t.Context(), lesson(t, test.changes), filepath.Join(os.TempDir(), "gfj-test-cache"))
			if err != nil {
				t.Fatal(err)
			}
			got := strings.Join(problems, "\n")
			if len(test.want) == 0 && got != "" {
				t.Errorf("unexpected problems:\n%s", got)
			}
			for _, want := range test.want {
				if !strings.Contains(got, want) {
					t.Errorf("the problems don't contain %q:\n%s", want, got)
				}
			}
		})
	}
}

func TestAnUnreadableLessonIsAnError(t *testing.T) {
	folder := lesson(t, nil)
	if err := os.Remove(filepath.Join(folder, "expected", "go.txt")); err != nil {
		t.Fatal(err)
	}
	if _, err := check(t.Context(), folder, t.TempDir()); err == nil {
		t.Error("a missing file must be an error")
	}
}

func TestCheckRunsTests(t *testing.T) {
	const (
		header   = "---\ntitle: x\nmode: test\n---\ntext"
		goTest   = "package shop\n\nimport \"testing\"\n\nfunc TestPrice(t *testing.T) {\n\tif 1+1 != 2 {\n\t\tt.Error(\"wrong\")\n\t}\n}\n"
		javaTest = "import org.junit.jupiter.api.Test; class PriceTest { @Test void price() { org.junit.jupiter.api.Assertions.assertEquals(2, 1 + 1); } }"
	)
	report := "=== RUN   TestPrice\n--- PASS: TestPrice (12.34s)\nPASS\n"
	folder := lesson(t, map[string]string{
		"lesson.md": header, "go/price_test.go": goTest, "java/PriceTest.java": javaTest, "expected/go.txt": report,
	})
	// The usual programs of lesson() don't belong here.
	for _, path := range []string{"go/main.go", "java/Main.java"} {
		if err := os.Remove(filepath.Join(folder, path)); err != nil {
			t.Fatal(err)
		}
	}
	cache := t.TempDir()
	problems, err := check(t.Context(), folder, cache)
	if err != nil {
		t.Fatal(err)
	}
	// Go's report fits, although it took another time. Java's isn't "one, two".
	if len(problems) != 1 || !strings.HasPrefix(problems[0], "java: line 1 of the output") {
		t.Errorf("problems = %q", problems)
	}
}

func TestJUnitIsTheSameAsInTheImage(t *testing.T) {
	dockerfile, err := os.ReadFile("../../../deploy/runner/Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{junitURL, junitSHA256} {
		if !strings.Contains(string(dockerfile), want) {
			t.Errorf("deploy/runner/Dockerfile doesn't contain %s", want)
		}
	}
}
