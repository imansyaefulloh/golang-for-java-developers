package email

import (
	"bytes"
	"io"
	"mime"
	"mime/quotedprintable"
	"net/mail"
	"strings"
	"testing"
	"time"
)

var pigura = mail.Address{Name: "Pigura", Address: "hello@pigura.example"}

func TestWrite(t *testing.T) {
	text := "Halo Dewi – " + strings.Repeat("a long line ", 20) + "\r\n"
	data, to, err := Message{"dewi@mail.example", "Selamat datang 🖼", text}.write(pigura, time.Now())
	if err != nil || to != "dewi@mail.example" {
		t.Fatalf("to %q, error %v", to, err)
	}
	for _, line := range bytes.Split(data, []byte("\r\n")) {
		if len(line) > 78 {
			t.Errorf("this line is too long for some servers: %q", line)
		}
	}
	m, err := mail.ReadMessage(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if subject, err := new(mime.WordDecoder).DecodeHeader(m.Header.Get("Subject")); subject != "Selamat datang 🖼" || err != nil {
		t.Errorf("subject %q, error %v", subject, err)
	}
	if _, err := m.Header.Date(); err != nil || m.Header.Get("Message-ID") == "" {
		t.Errorf("header %v, error %v", m.Header, err)
	}
	if body, err := io.ReadAll(quotedprintable.NewReader(m.Body)); string(body) != text || err != nil {
		t.Errorf("text %q, error %v", body, err)
	}
}

func TestNobodyAddsHeaders(t *testing.T) {
	attack := "Hello\r\nBcc: everybody@mail.example"
	data, _, err := Message{"dewi@mail.example", attack, ""}.write(pigura, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if m, err := mail.ReadMessage(bytes.NewReader(data)); err != nil || m.Header.Get("Bcc") != "" {
		t.Errorf("header %v, error %v", m.Header, err)
	}
	if _, _, err := (Message{To: "dewi@mail.example\r\nBcc: everybody@mail.example"}).write(pigura, time.Now()); err == nil {
		t.Error("two lines as an address: no error")
	}
}
