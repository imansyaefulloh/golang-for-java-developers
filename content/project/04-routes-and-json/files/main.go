package main

import (
	"log"
	"net/http"

	"example.com/url-shortener/internal/memory"
	"example.com/url-shortener/internal/web"
)

func main() {
	handler := web.NewHandler(memory.New(), "http://localhost:8080")

	log.Println("open http://localhost:8080")
	log.Fatal(http.ListenAndServe("localhost:8080", handler))
}
