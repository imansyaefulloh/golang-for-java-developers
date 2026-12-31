package main

import (
	"html/template"
	"log"
	"net/http"
)

// render answers with a page from the folder templates.
func render(w http.ResponseWriter, status int, name string, data any) {
	t, err := template.ParseFiles("templates/" + name)
	if err != nil {
		log.Print(err)
		http.Error(w, "Something went wrong.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := t.Execute(w, data); err != nil {
		log.Print(err)
	}
}
