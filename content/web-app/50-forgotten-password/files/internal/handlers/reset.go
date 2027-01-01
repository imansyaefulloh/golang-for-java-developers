package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"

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
