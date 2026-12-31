package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", home)
	http.HandleFunc("/request", showRequest)
	fmt.Println("Pigura runs at http://localhost:4000")
	log.Fatal(http.ListenAndServe("localhost:4000", nil))
}

func home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "<h1>Pigura</h1><p>A home for your photos.</p>")
}
