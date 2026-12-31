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
)

// oauthCookie has the state and the verifier, while the visitor is at the service.
const oauthCookie = "oauth"

// connect sends the visitor to the service.
func (a App) connect(w http.ResponseWriter, r *http.Request) error {
	if a.OAuth == nil {
		return models.ErrNotFound
	}
	state, verifier := rand.Text(), oauth2.GenerateVerifier()
	a.setCookie(w, oauthCookie, state+"."+verifier, 10*time.Minute)
	http.Redirect(w, r, a.OAuth.Address(state, verifier), http.StatusSeeOther)
	return nil
}

// finishConnect is where the service sends the visitor back to.
func (a App) finishConnect(w http.ResponseWriter, r *http.Request) error {
	if a.OAuth == nil {
		return models.ErrNotFound
	}
	verifier, err := a.checkState(w, r)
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
	err = a.Connections.Save(r.Context(), currentUser(r).ID, a.OAuth.Name, account.ID, account.Name)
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

// checkState makes sure that this browser has started the journey. It returns the verifier, and works only once.
func (a App) checkState(w http.ResponseWriter, r *http.Request) (string, error) {
	var state, verifier string
	if cookie, err := r.Cookie(oauthCookie); err == nil {
		state, verifier, _ = strings.Cut(cookie.Value, ".")
	}
	a.setCookie(w, oauthCookie, "", -time.Second)
	if state == "" || subtle.ConstantTimeCompare([]byte(state), []byte(r.FormValue("state"))) != 1 {
		return "", &visitorError{http.StatusBadRequest, "This took too long, or began in another browser. Start again.", errors.New("wrong state")}
	}
	return verifier, nil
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
