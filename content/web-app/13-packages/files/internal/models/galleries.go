// Package models has the data of the app and its rules.
package models

// Gallery is a gallery with the names of its photos.
type Gallery struct {
	Title  string
	Photos []string
}

// examples are here until the app has a database.
var examples = map[int64]Gallery{
	1: {"A day at the sea", []string{"Boats in the harbor", "Fish & chips"}},
	2: {"Birthday", nil},
}

// FindGallery returns the gallery with this number, and whether there is one.
func FindGallery(id int64) (Gallery, bool) {
	g, ok := examples[id]
	return g, ok
}
