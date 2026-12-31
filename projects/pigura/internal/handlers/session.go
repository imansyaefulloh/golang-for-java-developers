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

// accountPage is what the page about the account shows.
type accountPage struct {
	User      *models.User
	Service   string // "" if there is none to connect with
	Connected string // the name at the service
}

func (a App) showAccount(w http.ResponseWriter, r *http.Request) error {
	page := accountPage{User: currentUser(r)}
	if a.OAuth != nil {
		name, err := a.Connections.Name(r.Context(), page.User.ID, a.OAuth.Name)
		if err != nil {
			return err
		}
		page.Service, page.Connected = a.OAuth.Name, name
	}
	render(w, r, http.StatusOK, "account.html", page)
	return nil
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
