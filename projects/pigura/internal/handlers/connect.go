package handlers

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"
	"time"

	"golang.org/x/oauth2"

	"example.com/pigura/internal/models"
	"example.com/pigura/internal/oauth"
)

// oauthCookie has the purpose, the state and the verifier, while the visitor is at the service.
const oauthCookie = "oauth"

// What the visitor wants to do with the account.
const (
	toConnect = "connect"
	toSignIn  = "sign-in"
)

// visitService sends the visitor to the service.
func (a App) visitService(purpose string) http.HandlerFunc {
	return handle(func(w http.ResponseWriter, r *http.Request) error {
		if a.OAuth == nil {
			return models.ErrNotFound
		}
		state, verifier := rand.Text(), oauth2.GenerateVerifier()
		a.setCookie(w, oauthCookie, purpose+"."+state+"."+verifier, 10*time.Minute)
		http.Redirect(w, r, a.OAuth.Address(state, verifier), http.StatusSeeOther)
		return nil
	})
}

// comeBack is where the service sends the visitor back to.
func (a App) comeBack(w http.ResponseWriter, r *http.Request) error {
	if a.OAuth == nil {
		return models.ErrNotFound
	}
	purpose, verifier, err := a.checkState(w, r)
	if err != nil {
		return err
	}
	if r.FormValue("code") == "" { // The visitor has said no.
		a.notify(w, "not-connected")
		http.Redirect(w, r, "/account", http.StatusSeeOther)
		return nil
	}
	account, err := a.OAuth.Account(r.Context(), r.FormValue("code"), verifier)
	if err != nil {
		return &visitorError{http.StatusBadGateway, a.OAuth.Name + " didn't tell us who you are. Try it again.", err}
	}
	if purpose == toSignIn {
		return a.signInWith(w, r, account)
	}
	return a.saveConnection(w, r, account)
}

// signInWith signs in the user who has connected this account. It never creates or guesses one.
func (a App) signInWith(w http.ResponseWriter, r *http.Request, account oauth.Account) error {
	user, err := a.Connections.User(r.Context(), a.OAuth.Name, account.ID)
	if errors.Is(err, models.ErrNotFound) {
		a.notify(w, "connect-first")
		http.Redirect(w, r, "/sign-in", http.StatusSeeOther)
		return nil
	}
	if err != nil {
		return err
	}
	return a.startSession(w, r, user)
}

func (a App) saveConnection(w http.ResponseWriter, r *http.Request, account oauth.Account) error {
	user := currentUser(r)
	if user == nil {
		http.Redirect(w, r, "/sign-in", http.StatusSeeOther) // The session has ended meanwhile.
		return nil
	}
	err := a.Connections.Save(r.Context(), user.ID, a.OAuth.Name, account.ID, account.Name)
	if errors.Is(err, models.ErrConnected) {
		return &visitorError{http.StatusConflict, "This account is connected to another user of Pigura.", err}
	}
	if err != nil {
		return err
	}
	a.notify(w, "connected")
	http.Redirect(w, r, "/account", http.StatusSeeOther)
	return nil
}

// checkState makes sure that this browser has started the journey. It works only once.
func (a App) checkState(w http.ResponseWriter, r *http.Request) (purpose, verifier string, err error) {
	var state string
	if cookie, err := r.Cookie(oauthCookie); err == nil {
		purpose, state, _ = strings.Cut(cookie.Value, ".")
		state, verifier, _ = strings.Cut(state, ".")
	}
	a.setCookie(w, oauthCookie, "", -time.Second)
	if state == "" || subtle.ConstantTimeCompare([]byte(state), []byte(r.FormValue("state"))) != 1 {
		return "", "", &visitorError{http.StatusBadRequest, "This took too long, or began in another browser. Start again.", errors.New("wrong state")}
	}
	return purpose, verifier, nil
}

func (a App) disconnect(w http.ResponseWriter, r *http.Request) error {
	if a.OAuth == nil {
		return models.ErrNotFound
	}
	if err := a.Connections.Delete(r.Context(), currentUser(r).ID, a.OAuth.Name); err != nil {
		return err
	}
	a.notify(w, "disconnected")
	http.Redirect(w, r, "/account", http.StatusSeeOther)
	return nil
}
