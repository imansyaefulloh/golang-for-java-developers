package inbox

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestImport(t *testing.T) {
	folder := newFolder(t, map[string]string{
		"2.txt":     "RSI409173267\n",
		"1.txt":     " RSI123456782 \n",
		"empty.txt": "\n",
		"notes.md":  "not for us",
	})
	checkImport(t, folder, "RSI123456782", "RSI409173267")

	for _, name := range []string{"done/1.txt", "done/2.txt", "empty.txt", "notes.md"} {
		if _, err := os.Stat(filepath.Join(folder, name)); err != nil {
			t.Errorf("after the import: %v", err)
		}
	}
	checkImport(t, folder) // Everything was read already.
}

func TestImportUnknownFolder(t *testing.T) {
	if _, err := Import(filepath.Join(t.TempDir(), "gone")); err == nil {
		t.Error("a folder that doesn't exist should be an error")
	}
}

// newFolder returns a temporary folder with some files.
func newFolder(t *testing.T, files map[string]string) string {
	t.Helper()
	folder := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return folder
}

func checkImport(t *testing.T, folder string, want ...string) {
	t.Helper()
	got, err := Import(folder)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, want) {
		t.Errorf("Import = %q, want %q", got, want)
	}
}
