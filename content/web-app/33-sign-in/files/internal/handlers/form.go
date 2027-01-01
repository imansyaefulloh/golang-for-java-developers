package handlers

import (
	"net/http"
	"strings"
)

// readLogin reads the email address and the password from a form. If that fails, it answers the request.
func readLogin(w http.ResponseWriter, r *http.Request) (email, password string, ok bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 10_000)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "This form can't be read.", http.StatusBadRequest)
		return "", "", false
	}
	email = strings.ToLower(strings.TrimSpace(r.PostForm.Get("email")))
	return email, r.PostForm.Get("password"), true
}
