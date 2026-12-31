package handlers

import (
	"errors"
	"net/http"

	"example.com/pigura/internal/models"
)

const sessionCookie = "session"

// startSession signs the user in, and goes to the home page.
func (a App) startSession(w http.ResponseWriter, r *http.Request, user models.User) {
	token, err := a.Sessions.Create(r.Context(), user.ID)
	if err != nil {
		fail(w, err)
		return
	}
	a.setCookie(w, sessionCookie, token, models.SessionLife)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// currentUser returns who sent the request, or nil if nobody is signed in.
func (a App) currentUser(r *http.Request) (*models.User, error) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return nil, nil // There is no cookie.
	}
	user, err := a.Sessions.User(r.Context(), cookie.Value)
	if errors.Is(err, models.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}
