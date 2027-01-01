package main

import (
	"errors"
	"fmt"
)

// publicError has a message that visitors may read.
type publicError struct {
	message string
	cause   error
}

func (e *publicError) Error() string { return e.message }
func (e *publicError) Unwrap() error { return e.cause }

var errDatabase = errors.New("no connection to 10.0.0.7")

func signUp(email string) error {
	switch email {
	case "":
		return &publicError{"Enter an email address.", nil}
	case "dewi@mail.example":
		cause := errors.New("users_email_key")
		return &publicError{"This address is taken.", cause}
	case "budi@mail.example":
		return fmt.Errorf("create a user: %w", errDatabase)
	}
	return nil
}

func handle(email string) {
	fmt.Printf("sign up %q\n", email)
	err := signUp(email)
	if err == nil {
		fmt.Println("  page: Welcome!")
		return
	}
	message := "Something went wrong."
	if p, ok := errors.AsType[*publicError](err); ok {
		message = p.message
	} else {
		fmt.Println("  log: ", err)
	}
	fmt.Println("  page:", message)
}

func main() {
	handle("")
	handle("dewi@mail.example")
	handle("budi@mail.example")
	handle("citra@mail.example")
}
