package email

import (
	"fmt"
	"net/mail"
	"net/smtp"
	"time"
)

// Send gives the message to the mail server at this address.
func Send(server string, from mail.Address, m Message) error {
	data, to, err := m.write(from, time.Now())
	if err != nil {
		return err
	}
	if err := smtp.SendMail(server, nil, from.Address, []string{to}, data); err != nil {
		return fmt.Errorf("send an email: %w", err)
	}
	return nil
}
