// Command email sends a test email.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"example.com/pigura/internal/email"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) != 2 {
		log.Fatal("Use: email <address>")
	}
	sender, err := email.FromEnvironment(os.Getenv)
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err = sender.Send(ctx, email.Message{
		To:      os.Args[1],
		Subject: "A test 🖼",
		Text:    "If you can read this, Pigura can send emails.\r\n",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Sent through", sender.Server)
}
