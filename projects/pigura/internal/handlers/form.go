package handlers

import (
	"net/http"
	"strings"
)

// readLogin reads the email address and the password from a form.
func readLogin(w http.ResponseWriter, r *http.Request) (email, password string, err error) {
	r.Body = http.MaxBytesReader(w, r.Body, 10_000)
	if err := r.ParseForm(); err != nil {
		return "", "", &visitorError{http.StatusBadRequest, "This form can't be read.", err}
	}
	email = strings.ToLower(strings.TrimSpace(r.PostForm.Get("email")))
	return email, r.PostForm.Get("password"), nil
}
