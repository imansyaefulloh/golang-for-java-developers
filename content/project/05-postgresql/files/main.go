package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"example.com/url-shortener/internal/postgres"
	"example.com/url-shortener/internal/web"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}
	store, err := postgres.Open(context.Background(), databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	handler := web.NewHandler(store, "http://localhost:8080")

	log.Println("open http://localhost:8080")
	log.Fatal(http.ListenAndServe("localhost:8080", handler))
}
