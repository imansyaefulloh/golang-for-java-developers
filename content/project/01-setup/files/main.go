package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, "Hello from the URL shortener")
	})

	log.Println("open http://localhost:8080")
	log.Fatal(http.ListenAndServe("localhost:8080", mux))
}
