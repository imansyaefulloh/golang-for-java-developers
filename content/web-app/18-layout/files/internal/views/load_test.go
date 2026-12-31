package views

import (
	"strings"
	"testing"
	"testing/fstest"
)

// file returns a file that exists only in memory.
func file(content string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(content)}
}

func TestLoadFindsMistakes(t *testing.T) {
	_, err := load(fstest.MapFS{"layout.html": file("<p>"), "good.html": file("<p>"), "broken.html": file("<p>{{if .}}")})
	if err == nil || !strings.Contains(err.Error(), "broken.html") {
		t.Errorf("error is %v, want one about broken.html", err)
	}
	if _, err := load(fstest.MapFS{}); err == nil {
		t.Error("an empty folder has no error")
	}
}
