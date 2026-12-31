package handlers

import (
	"errors"
	"net/http"
	"time"

	"example.com/pigura/internal/models"
	"example.com/pigura/internal/views"
)

const sessionCookie = "session"

// startSession signs the user in, and goes to the account page.
func (a App) startSession(w http.ResponseWriter, r *http.Request, user models.User) {
	token, err := a.Sessions.Create(r.Context(), user.ID)
	if err != nil {
		fail(w, err)
		return
	}
	a.setCookie(w, sessionCookie, token, models.SessionLife)
	http.Redirect(w, r, "/account", http.StatusSeeOther)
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

func (a App) showAccount(w http.ResponseWriter, r *http.Request) {
	user, err := a.currentUser(r)
	if err != nil {
		fail(w, err)
		return
	}
	if user == nil {
		http.Redirect(w, r, "/sign-in", http.StatusSeeOther)
		return
	}
	views.Render(w, http.StatusOK, "account.html", user)
}

// signOut ends the session in the database, and deletes the cookie.
func (a App) signOut(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		if err := a.Sessions.Delete(r.Context(), cookie.Value); err != nil {
			fail(w, err)
			return
		}
	}
	a.setCookie(w, sessionCookie, "", -time.Second)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
