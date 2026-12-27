package main

import (
	"fmt"
	"log"
	"net/http"

	"example.com/url-shortener/internal/link"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, "A new code:", link.NewCode())
	})

	log.Println("open http://localhost:8080")
	log.Fatal(http.ListenAndServe("localhost:8080", mux))
}
