// Package views turns data into pages.
package views

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
)

// Page is what every page gets.
type Page struct {
	SignedIn bool   // for the navigation
	Notice   string // a message about what has just happened
	Data     any    // for the content
}

// Render answers with a whole page, or with an error message.
func Render(w http.ResponseWriter, status int, name string, data Page) {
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
func fill(name string, data Page) ([]byte, error) {
	t, ok := pages[name]
	if !ok {
		return nil, fmt.Errorf("there is no template %s", name)
	}
	var page bytes.Buffer
	if err := t.Execute(&page, data); err != nil {
		return nil, err
	}
	return page.Bytes(), nil
}
