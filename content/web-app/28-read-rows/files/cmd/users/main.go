// Command users lists all users, or shows the one with an email address.
package main

import (
	"cmp"
	"context"
	"fmt"
	"log"
	"os"

	"example.com/pigura/internal/models"
)

func main() {
	log.SetFlags(0)
	ctx := context.Background()
	db, err := models.Open(ctx, cmp.Or(os.Getenv("DATABASE_URL"), models.LocalDatabase))
	if err != nil {
		log.Fatal(err)
	}
	users := models.Users{DB: db}

	if len(os.Args) > 1 {
		user, err := users.ByEmail(ctx, os.Args[1])
		if err != nil {
			log.Fatal(err)
		}
		show(user)
		return
	}
	all, err := users.All(ctx)
	if err != nil {
		log.Fatal(err)
	}
	for _, user := range all {
		show(user)
	}
}

func show(user models.User) {
	fmt.Printf("%4d  %s  %s\n", user.ID, user.CreatedAt.Format("2006-01-02 15:04"), user.Email)
}
