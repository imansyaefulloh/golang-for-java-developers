package main

import (
	"cmp"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"example.com/pigura/internal/handlers"
	"example.com/pigura/internal/models"
)

func main() {
	db, err := models.Open(context.Background(), cmp.Or(os.Getenv("DATABASE_URL"), models.LocalDatabase))
	if err != nil {
		log.Fatal(err)
	}
	app := handlers.App{
		DB:            db,
		Users:         models.Users{DB: db},
		Sessions:      models.Sessions{DB: db},
		SecureCookies: os.Getenv("SECURE_COOKIES") == "true",
	}
	fmt.Println("Pigura runs at http://localhost:4000")
	log.Fatal(http.ListenAndServe("localhost:4000", app.Routes()))
}
