package main

import (
	"cmp"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"example.com/pigura/internal/email"
	"example.com/pigura/internal/handlers"
	"example.com/pigura/internal/models"
	"example.com/pigura/internal/photos"
)

func main() {
	db, err := models.Open(context.Background(), cmp.Or(os.Getenv("DATABASE_URL"), models.LocalDatabase))
	if err != nil {
		log.Fatal(err)
	}
	mailer, err := email.FromEnvironment(os.Getenv)
	if err != nil {
		log.Fatal(err)
	}
	app := handlers.App{
		DB:            db,
		Users:         models.Users{DB: db},
		Sessions:      models.Sessions{DB: db},
		Resets:        models.Resets{DB: db},
		Galleries:     models.Galleries{DB: db},
		Photos:        photos.Store{Dir: cmp.Or(os.Getenv("PHOTOS_DIR"), "uploads")},
		Mailer:        mailer,
		Jobs:          &handlers.Jobs{},
		BaseURL:       cmp.Or(os.Getenv("BASE_URL"), "http://localhost:4000"),
		SecureCookies: os.Getenv("SECURE_COOKIES") == "true",
	}
	fmt.Println("Pigura runs at http://localhost:4000")
	log.Fatal(http.ListenAndServe("localhost:4000", app.Routes()))
}
