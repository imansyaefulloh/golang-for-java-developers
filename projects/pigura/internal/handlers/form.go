package handlers

import (
	"net/http"
	"strings"
)

// readForm reads a small form into r.PostForm.
func readForm(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, 10_000)
	if err := r.ParseForm(); err != nil {
		return &visitorError{http.StatusBadRequest, "This form can't be read.", err}
	}
	return nil
}

// readLogin reads the email address and the password from a form.
func readLogin(w http.ResponseWriter, r *http.Request) (email, password string, err error) {
	if err := readForm(w, r); err != nil {
		return "", "", err
	}
	email = strings.ToLower(strings.TrimSpace(r.PostForm.Get("email")))
	return email, r.PostForm.Get("password"), nil
}
