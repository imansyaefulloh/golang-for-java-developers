// Package views turns data into pages.
package views

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
)

// Folder has the templates. The path starts where the app runs.
var Folder = "templates"

// Render answers with a whole page, or with an error message.
func Render(w http.ResponseWriter, status int, name string, data any) {
	page, err := fill(name, data)
	if err != nil {
		log.Print(err)
		http.Error(w, "Something went wrong.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := w.Write(page); err != nil {
		log.Print(err)
	}
}

// fill puts the data into a template.
func fill(name string, data any) ([]byte, error) {
	t, err := template.ParseFiles(filepath.Join(Folder, name))
	if err != nil {
		return nil, err
	}
	var page bytes.Buffer
	if err := t.Execute(&page, data); err != nil {
		return nil, err
	}
	return page.Bytes(), nil
}
