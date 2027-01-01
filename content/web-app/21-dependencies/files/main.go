package main

import (
	"fmt"
	"log"
	"net/http"

	"example.com/pigura/internal/handlers"
	"example.com/pigura/internal/models"
)

func main() {
	app := handlers.App{Users: &models.Users{}}
	fmt.Println("Pigura runs at http://localhost:4000")
	log.Fatal(http.ListenAndServe("localhost:4000", app.Routes()))
}
