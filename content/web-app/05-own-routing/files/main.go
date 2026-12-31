package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", route)
	fmt.Println("Pigura runs at http://localhost:4000")
	log.Fatal(http.ListenAndServe("localhost:4000", nil))
}

// route chooses the function that answers a request.
func route(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/":
		home(w, r)
	case "/contact":
		contact(w, r)
	case "/request":
		showRequest(w, r)
	default:
		notFound(w, r)
	}
}

func home(w http.ResponseWriter, r *http.Request) {
	writePage(w, http.StatusOK, "<h1>Pigura</h1><p>A home for your photos.</p>")
}

func contact(w http.ResponseWriter, r *http.Request) {
	writePage(w, http.StatusOK, `Questions? Write to <a href="mailto:hello@pigura.example">hello@pigura.example</a>.`)
}

func notFound(w http.ResponseWriter, r *http.Request) {
	writePage(w, http.StatusNotFound, `<h1>Page not found</h1><p><a href="/">Go to the home page</a></p>`)
}

// writePage answers with HTML.
func writePage(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	fmt.Fprint(w, body)
}
