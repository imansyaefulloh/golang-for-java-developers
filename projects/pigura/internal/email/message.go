// Package email writes and sends emails.
package email

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net/mail"
	"time"
)

// Message is an email with plain text to one person.
type Message struct {
	To      string
	Subject string
	Text    string
}

// write returns the message as it travels, and the address of the receiver.
func (m Message) write(from mail.Address, now time.Time) (data []byte, to string, err error) {
	receiver, err := mail.ParseAddress(m.To)
	if err != nil {
		return nil, "", fmt.Errorf("read the address of the receiver: %w", err)
	}
	var b bytes.Buffer
	header := func(name, value string) { fmt.Fprintf(&b, "%s: %s\r\n", name, value) }
	header("From", from.String())
	header("To", receiver.String())
	header("Subject", mime.QEncoding.Encode("utf-8", m.Subject))
	header("Date", now.Format(time.RFC1123Z))
	header("Message-ID", "<"+rand.Text()+"@pigura.example>")
	header("MIME-Version", "1.0")
	header("Content-Type", "text/plain; charset=utf-8")
	header("Content-Transfer-Encoding", "quoted-printable")
	b.WriteString("\r\n")

	body := quotedprintable.NewWriter(&b)
	if _, err := body.Write([]byte(m.Text)); err != nil {
		return nil, "", err
	}
	if err := body.Close(); err != nil {
		return nil, "", err
	}
	return b.Bytes(), receiver.Address, nil
}
