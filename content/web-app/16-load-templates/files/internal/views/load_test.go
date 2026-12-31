package views

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// folderWith returns a folder with these files. It disappears after the test.
func folderWith(t *testing.T, files map[string]string) string {
	folder := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return folder
}

func TestLoadFindsMistakes(t *testing.T) {
	folder := folderWith(t, map[string]string{"good.html": "<p>", "broken.html": "<p>{{if .}}"})
	if err := Load(folder); err == nil || !strings.Contains(err.Error(), "broken.html") {
		t.Errorf("error is %v, want one about broken.html", err)
	}
	if err := Load(t.TempDir()); err == nil {
		t.Error("an empty folder has no error")
	}
}
