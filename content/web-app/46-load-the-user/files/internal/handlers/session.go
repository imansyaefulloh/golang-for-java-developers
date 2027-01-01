package handlers

import (
	"net/http"
	"time"

	"example.com/pigura/internal/models"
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

func showAccount(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	if user == nil {
		http.Redirect(w, r, "/sign-in", http.StatusSeeOther)
		return
	}
	render(w, r, http.StatusOK, "account.html", user)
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
