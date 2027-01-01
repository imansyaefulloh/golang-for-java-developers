package views

import (
	"errors"
	"fmt"
	"html/template"
	"io/fs"

	"example.com/pigura/templates"
)

// pages has all templates by the names of their files.
var pages = must(load(templates.Files))

// load reads all templates.
func load(files fs.FS) (map[string]*template.Template, error) {
	names, err := fs.Glob(files, "*.html")
	if err != nil {
		return nil, fmt.Errorf("find templates: %w", err)
	}
	if len(names) == 0 {
		return nil, errors.New("there are no templates")
	}
	loaded := map[string]*template.Template{}
	for _, name := range names {
		t, err := template.ParseFS(files, name)
		if err != nil {
			return nil, fmt.Errorf("read templates: %w", err)
		}
		loaded[name] = t
	}
	return loaded, nil
}

// must stops the program if there is an error.
func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}
