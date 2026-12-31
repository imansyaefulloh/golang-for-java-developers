package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", home)
	http.HandleFunc("/contact", contact)
	http.HandleFunc("/request", showRequest)
	fmt.Println("Pigura runs at http://localhost:4000")
	log.Fatal(http.ListenAndServe("localhost:4000", nil))
}

func home(w http.ResponseWriter, r *http.Request) {
	writePage(w, "<h1>Pigura</h1><p>A home for your photos.</p>")
}

func contact(w http.ResponseWriter, r *http.Request) {
	writePage(w, `Questions? Write to <a href="mailto:hello@pigura.example">hello@pigura.example</a>.`)
}

// writePage answers with HTML.
func writePage(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, body)
}
