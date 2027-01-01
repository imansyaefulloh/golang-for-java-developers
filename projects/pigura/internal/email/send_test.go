package email

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

func TestFromEnvironment(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want string // the server, or a part of the error
	}{
		{"nothing", nil, "localhost:1025"},
		{"a real server", map[string]string{"SMTP_SERVER": "smtp.mail.example:587", "SMTP_USER": "pigura", "SMTP_PASSWORD": "secret", "EMAIL_FROM": "hello@pigura.example"}, "smtp.mail.example:587"},
		{"no port", map[string]string{"SMTP_SERVER": "smtp.mail.example", "EMAIL_FROM": "hello@pigura.example"}, "SMTP_SERVER"},
		{"no password", map[string]string{"SMTP_SERVER": "smtp.mail.example:587", "SMTP_USER": "pigura", "EMAIL_FROM": "hello@pigura.example"}, "SMTP_PASSWORD"},
		{"no sender", map[string]string{"SMTP_SERVER": "smtp.mail.example:587"}, "EMAIL_FROM"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := FromEnvironment(func(name string) string { return tt.env[name] })
			if err != nil {
				if !strings.Contains(err.Error(), tt.want) || strings.Contains(err.Error(), "secret") {
					t.Errorf("error %q, want one about %s", err, tt.want)
				}
			} else if s.Server != tt.want || s.From.Address != "hello@pigura.example" {
				t.Errorf("got %+v", s)
			}
		})
	}
}

func TestSendToTheTestMailbox(t *testing.T) {
	server, mailbox := os.Getenv("TEST_SMTP_ADDRESS"), os.Getenv("TEST_MAILPIT_URL")
	if server == "" || mailbox == "" {
		t.Skip("TEST_SMTP_ADDRESS and TEST_MAILPIT_URL are not set, so there is no mailbox to test with")
	}
	to := strings.ToLower(rand.Text()) + "@mail.example"
	if err := (Sender{Server: server, From: pigura}).Send(t.Context(), Message{to, "Selamat datang 🖼", "Halo\r\n"}); err != nil {
		t.Fatal(err)
	}
	resp, err := http.Get(mailbox + "/api/v1/search?query=" + url.QueryEscape("to:"+to))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var found struct {
		Messages []struct{ Subject, Snippet string }
	}
	if err := json.NewDecoder(resp.Body).Decode(&found); err != nil {
		t.Fatal(err)
	}
	if len(found.Messages) != 1 || found.Messages[0].Subject != "Selamat datang 🖼" || found.Messages[0].Snippet != "Halo" {
		t.Errorf("the mailbox has %+v", found.Messages)
	}
}

// fakeServer answers each line with the next text, and then says nothing more.
func fakeServer(t *testing.T, answers ...string) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		lines := bufio.NewScanner(conn)
		for _, answer := range answers {
			fmt.Fprintf(conn, "%s\r\n", answer)
			lines.Scan()
		}
		lines.Scan()
	}()
	return listener.Addr().String()
}

func TestSendFails(t *testing.T) {
	message := Message{To: "dewi@mail.example"}
	tests := []struct {
		name   string
		sender Sender
		want   string
	}{
		{"nobody there", Sender{Server: "127.0.0.1:1"}, "connection refused"},
		{"unknown receiver", Sender{Server: fakeServer(t, "220 hi", "250 hi", "250 ok", "550 nobody here")}, "nobody here"},
		{"silent server", Sender{Server: fakeServer(t)}, "deadline exceeded"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
			defer cancel()
			if err := tt.sender.Send(ctx, message); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %v, want %q", err, tt.want)
			}
		})
	}
}

func TestSendSaysThatTheTimeIsUp(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	err := Sender{Server: fakeServer(t)}.Send(ctx, Message{To: "dewi@mail.example"})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("error %v, want %v in it", err, context.DeadlineExceeded)
	}
}
