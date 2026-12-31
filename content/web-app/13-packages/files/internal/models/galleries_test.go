package models

import "testing"

func TestFindGallery(t *testing.T) {
	if g, ok := FindGallery(1); !ok || g.Title != "A day at the sea" {
		t.Errorf("gallery 1 is %v, %t", g, ok)
	}
	if g, ok := FindGallery(3); ok {
		t.Errorf("found gallery 3: %v", g)
	}
}
