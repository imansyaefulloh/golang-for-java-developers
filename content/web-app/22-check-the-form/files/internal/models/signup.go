package models

import (
	"net/mail"
	"unicode/utf8"
)

// SignUp is what somebody enters to get an account.
type SignUp struct {
	Email    string
	Password string
}

// Check returns a message for each field that is wrong.
func (s SignUp) Check() map[string]string {
	problems := map[string]string{}
	if address, err := mail.ParseAddress(s.Email); err != nil || address.Address != s.Email {
		problems["email"] = "Enter an email address, such as dewi@mail.example."
	}
	if utf8.RuneCountInString(s.Password) < 8 {
		problems["password"] = "Use at least 8 characters."
	} else if len(s.Password) > 72 {
		problems["password"] = "This password is too long."
	}
	return problems
}
