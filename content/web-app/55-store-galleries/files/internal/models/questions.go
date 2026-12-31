// Package models has the data of the app and its rules.
package models

// Question is something that visitors often ask.
type Question struct {
	Text   string
	Answer string
}

// Questions returns all questions in the order of the page.
func Questions() []Question {
	return []Question{
		{"Is Pigura free?", "Yes. You run it yourself."},
		{"Who can see my photos?", "Only you, until you publish a gallery."},
		{"Which photos can I upload?", "JPEG, PNG, GIF and WebP."},
	}
}
