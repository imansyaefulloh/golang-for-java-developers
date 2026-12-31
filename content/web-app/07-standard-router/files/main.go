package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.Handle("GET /{$}", home)
	mux.Handle("GET /contact", contact)
	mux.Handle("GET /questions", questions)
	mux.HandleFunc("GET /request", showRequest)
	mux.Handle("/", notFound)

	fmt.Println("Pigura runs at http://localhost:4000")
	log.Fatal(http.ListenAndServe("localhost:4000", logRequests(mux)))
}
