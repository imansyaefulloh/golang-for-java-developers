package main

import (
	"bytes"
	"embed"
	"html/template"
	"log"
	"net/http"
	"time"
)

//go:embed pages
var pageFiles embed.FS

// The pages show times as the clock of the shop does, wherever the program runs.
var pages = template.Must(template.New("").Funcs(template.FuncMap{
	"day":    func(t time.Time) string { return t.In(shopZone).Format("2 Jan 2006") },
	"minute": func(t time.Time) string { return t.In(shopZone).Format("2 Jan 2006 15:04") },
}).ParseFS(pageFiles, "pages/*.html"))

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
