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
	if problem := PasswordProblem(s.Password); problem != "" {
		problems["password"] = problem
	}
	return problems
}

// PasswordProblem says what is wrong with a new password, or returns "".
func PasswordProblem(password string) string {
	if utf8.RuneCountInString(password) < 8 {
		return "Use at least 8 characters."
	}
	if len(password) > 72 {
		return "This password is too long."
	}
	return ""
}
