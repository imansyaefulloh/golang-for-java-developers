package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	path := filepath.Join(t.TempDir(), "labels.txt")
	for _, label := range []string{"one\n", "two\n"} {
		if err := run(strings.NewReader(label), path, false); err != nil {
			t.Fatal(err)
		}
	}
	if err := run(strings.NewReader("three\n"), path, true); err == nil {
		t.Error("no error without paper")
	}
	if err := run(strings.NewReader(""), path, false); err == nil {
		t.Error("no error for an empty label")
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := "one\n\ntwo\n\n"; string(got) != want {
		t.Errorf("the file contains %q, want %q", got, want)
	}
}
