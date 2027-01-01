package price

import (
	"os"
	"strings"
	"testing"
)

func TestOf(t *testing.T) {
	for grams, want := range map[int]int{-1: 0, 0: 0, 500: 3, 501: 7} {
		if got := Of(grams); got != want {
			t.Errorf("Of(%d) = %d, want %d", grams, got, want)
		}
	}
}

// Files next to the solution must be there, too.
func TestFile(t *testing.T) {
	content, err := os.ReadFile("testdata/highest.txt")
	if err != nil || strings.TrimSpace(string(content)) != "7" {
		t.Errorf("read %q, error %v; want 7", content, err)
	}
}
