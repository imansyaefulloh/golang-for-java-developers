package main

import (
	"bytes"
	"embed"
	"html/template"
	"log"
	"net/http"
)

//go:embed pages
var pageFiles embed.FS

var pages = template.Must(template.ParseFS(pageFiles, "pages/*.html"))

// writePage sends a page. The page is complete before the first byte is sent,
// so a mistake never ends in half a page.
func writePage(w http.ResponseWriter, status int, name string, data any) {
	var page bytes.Buffer
	if err := pages.ExecuteTemplate(&page, name, data); err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	page.WriteTo(w)
}

// fail tells the visitor that something went wrong, and only the log says what.
func fail(w http.ResponseWriter, err error) {
	log.Println(err)
	http.Error(w, "Something went wrong", http.StatusInternalServerError)
}
