package views

import (
	"errors"
	"fmt"
	"html/template"
	"path/filepath"
)

// pages has all templates by the names of their files.
var pages map[string]*template.Template

// Load reads all templates of a folder. Call it before the first Render.
func Load(folder string) error {
	files, err := filepath.Glob(filepath.Join(folder, "*.html"))
	if err != nil {
		return fmt.Errorf("find templates: %w", err)
	}
	if len(files) == 0 {
		return errors.New("there are no templates in " + folder)
	}
	loaded := map[string]*template.Template{}
	for _, file := range files {
		t, err := template.ParseFiles(file)
		if err != nil {
			return fmt.Errorf("read templates: %w", err)
		}
		loaded[filepath.Base(file)] = t
	}
	pages = loaded
	return nil
}
