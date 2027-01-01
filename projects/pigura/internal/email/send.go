package email

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"time"
)

// Sender knows the mail server.
type Sender struct {
	Server   string // with the port
	User     string // empty if the server wants no password
	Password string
	From     mail.Address
}

// FromEnvironment reads the settings. Without any, it uses the test mailbox of compose.yaml.
func FromEnvironment(getenv func(string) string) (Sender, error) {
	s := Sender{Server: getenv("SMTP_SERVER"), User: getenv("SMTP_USER"), Password: getenv("SMTP_PASSWORD")}
	from := getenv("EMAIL_FROM")
	if s.Server == "" {
		s.Server, from = "localhost:1025", "Pigura <hello@pigura.example>"
	}
	if _, _, err := net.SplitHostPort(s.Server); err != nil {
		return Sender{}, fmt.Errorf("SMTP_SERVER: %w", err)
	}
	if (s.User == "") != (s.Password == "") {
		return Sender{}, errors.New("SMTP_USER and SMTP_PASSWORD must be set together")
	}
	address, err := mail.ParseAddress(from)
	if err != nil {
		return Sender{}, fmt.Errorf("EMAIL_FROM: %w", err)
	}
	s.From = *address
	return s, nil
}

// Send gives the message to the mail server, and stops when the context ends.
func (s Sender) Send(ctx context.Context, m Message) error {
	data, to, err := m.write(s.From, time.Now())
	if err != nil {
		return err
	}
	if err := s.deliver(ctx, to, data); err != nil {
		if ctx.Err() != nil {
			err = fmt.Errorf("%w: %w", ctx.Err(), err) // The connection only knows that it was closed.
		}
		return fmt.Errorf("send an email: %w", err)
	}
	return nil
}

func (s Sender) deliver(ctx context.Context, to string, data []byte) error {
	host, _, err := net.SplitHostPort(s.Server)
	if err != nil {
		return err
	}
	conn, err := new(net.Dialer).DialContext(ctx, "tcp", s.Server)
	if err != nil {
		return err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() }) // ends every step below
	defer stop()

	c, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(&tls.Config{ServerName: host}); err != nil {
			return err
		}
	}
	if s.User != "" {
		// PlainAuth refuses to send the password without encryption.
		if err := c.Auth(smtp.PlainAuth("", s.User, s.Password, host)); err != nil {
			return err
		}
	}
	if err := c.Mail(s.From.Address); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	body, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := body.Write(data); err != nil {
		return err
	}
	if err := body.Close(); err != nil {
		return err
	}
	return c.Quit()
}
