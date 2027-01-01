// Command email sends a test email.
package main

import (
	"fmt"
	"log"
	"net/mail"
	"os"

	"example.com/pigura/internal/email"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) != 2 {
		log.Fatal("Use: email <address>")
	}
	from := mail.Address{Name: "Pigura", Address: "hello@pigura.example"}
	err := email.Send("localhost:1025", from, email.Message{
		To:      os.Args[1],
		Subject: "A test 🖼",
		Text:    "If you can read this, Pigura can send emails.\r\n",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Sent. Look at http://localhost:8025")
}
