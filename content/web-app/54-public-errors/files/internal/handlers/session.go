package handlers

import (
	"net/http"
	"time"

	"example.com/pigura/internal/models"
)

const sessionCookie = "session"

// startSession signs the user in, and goes to the account page.
func (a App) startSession(w http.ResponseWriter, r *http.Request, user models.User) error {
	token, err := a.Sessions.Create(r.Context(), user.ID)
	if err != nil {
		return err
	}
	a.setCookie(w, sessionCookie, token, models.SessionLife)
	http.Redirect(w, r, "/account", http.StatusSeeOther)
	return nil
}

func showAccount(w http.ResponseWriter, r *http.Request) {
	render(w, r, http.StatusOK, "account.html", currentUser(r))
}

// signOut ends the session in the database, and deletes the cookie.
func (a App) signOut(w http.ResponseWriter, r *http.Request) error {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		if err := a.Sessions.Delete(r.Context(), cookie.Value); err != nil {
			return err
		}
	}
	a.setCookie(w, sessionCookie, "", -time.Second)
	a.notify(w, "signed-out")
	http.Redirect(w, r, "/", http.StatusSeeOther)
	return nil
}

// signOutEverywhere ends all sessions of the user, also those on other devices.
func (a App) signOutEverywhere(w http.ResponseWriter, r *http.Request) error {
	if err := a.Sessions.DeleteAll(r.Context(), currentUser(r).ID); err != nil {
		return err
	}
	a.setCookie(w, sessionCookie, "", -time.Second)
	a.notify(w, "signed-out-everywhere")
	http.Redirect(w, r, "/", http.StatusSeeOther)
	return nil
}
