package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"example.com/pigura/internal/email"
	"example.com/pigura/internal/models"
)

const (
	forgotPassword page = "forgot-password.html"
	resetSent      page = "reset-sent.html"
)

// askForReset gives everybody the same answer, at once. The work happens in the background.
func (a App) askForReset(w http.ResponseWriter, r *http.Request) {
	address, _, ok := readLogin(w, r)
	if !ok {
		return
	}
	a.Jobs.Go(func(ctx context.Context) error { return a.sendReset(ctx, address) })
	http.Redirect(w, r, "/reset-sent", http.StatusSeeOther)
}

// sendReset sends a link for a new password, if the address has an account.
func (a App) sendReset(ctx context.Context, address string) error {
	token, err := a.Resets.Create(ctx, address)
	if errors.Is(err, models.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	link := a.BaseURL + "/reset-password?token=" + url.QueryEscape(token)
	return a.Mailer.Send(ctx, email.Message{
		To:      address,
		Subject: "Your new password for Pigura",
		Text:    fmt.Sprintf(resetText, link),
	})
}

const resetText = "Hello,\r\n\r\n" +
	"open this link to choose a new password. It works once, for one hour:\r\n\r\n%s\r\n\r\n" +
	"If you didn't ask for this, you can ignore this email.\r\n"

// newPasswordPage is what the page with the new password shows.
type newPasswordPage struct {
	Token   string
	Problem string
	Invalid bool // The link no longer works.
}

func showNewPassword(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Referrer-Policy", "no-referrer") // The address of this page is a secret.
	render(w, r, http.StatusOK, "new-password.html", newPasswordPage{Token: r.URL.Query().Get("token")})
}

func (a App) changePassword(w http.ResponseWriter, r *http.Request) {
	_, password, ok := readLogin(w, r)
	if !ok {
		return
	}
	token := r.PostForm.Get("token")
	if problem := models.PasswordProblem(password); problem != "" {
		render(w, r, http.StatusUnprocessableEntity, "new-password.html", newPasswordPage{Token: token, Problem: problem})
		return
	}
	err := a.Resets.ChangePassword(r.Context(), token, password)
	if errors.Is(err, models.ErrNotFound) {
		render(w, r, http.StatusUnprocessableEntity, "new-password.html", newPasswordPage{Invalid: true})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	a.setCookie(w, sessionCookie, "", -time.Second)
	a.notify(w, "password-changed")
	http.Redirect(w, r, "/sign-in", http.StatusSeeOther)
}
