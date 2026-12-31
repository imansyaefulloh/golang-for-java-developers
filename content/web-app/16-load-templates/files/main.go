package main

import (
	"fmt"
	"log"
	"net/http"

	"example.com/pigura/internal/handlers"
	"example.com/pigura/internal/views"
)

func main() {
	if err := views.Load("templates"); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Pigura runs at http://localhost:4000")
	log.Fatal(http.ListenAndServe("localhost:4000", handlers.Routes()))
}
