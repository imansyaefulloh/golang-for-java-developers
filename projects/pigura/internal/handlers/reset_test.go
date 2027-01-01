package handlers

import (
	"bytes"
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
)

// logged returns what f writes to the log.
func logged(t *testing.T, f func()) string {
	t.Helper()
	var out bytes.Buffer
	log.SetOutput(&out)
	defer log.SetOutput(os.Stderr)
	f()
	return out.String()
}

func TestAskForReset(t *testing.T) {
	for address, emails := range map[string]int{" Dewi@Mail.example ": 1, "nobody@mail.example": 0, "": 0} {
		app := newApp(dewi)
		w := post(app, "/forgot-password", url.Values{"email": {address}})
		if to := w.Header().Get("Location"); w.Code != http.StatusSeeOther || to != "/reset-sent" {
			t.Errorf("%q: got %d to %q", address, w.Code, to)
		}
		app.Jobs.Wait()
		sent := app.Mailer.(*fakeMailer).sent
		if len(sent) != emails {
			t.Errorf("%q: %d emails, want %d", address, len(sent), emails)
		}
		if emails == 1 && (sent[0].To != "dewi@mail.example" || !strings.Contains(sent[0].Text, "\r\nhttps://pigura.example/reset-password?token=reset%2Bdewi%40mail.example\r\n")) {
			t.Errorf("sent %+v", sent[0])
		}
	}
}

func TestResetFailsOnlyInTheLog(t *testing.T) {
	broken := errors.New("no connection to 10.0.0.7")
	for name, change := range map[string]func(*App){
		"store":  func(a *App) { a.Resets.(*fakeResets).err = broken },
		"mailer": func(a *App) { a.Mailer = &fakeMailer{err: broken} },
	} {
		app := newApp(dewi)
		change(&app)
		out := logged(t, func() {
			w := post(app, "/forgot-password", url.Values{"email": {"dewi@mail.example"}})
			app.Jobs.Wait()
			if w.Code != http.StatusSeeOther {
				t.Errorf("%s: got %d %q", name, w.Code, w.Body)
			}
		})
		if !strings.Contains(out, "10.0.0.7") {
			t.Errorf("%s: the log is %q", name, out)
		}
	}
}

func TestPanicInAJob(t *testing.T) {
	jobs := &Jobs{}
	out := logged(t, func() {
		jobs.Go(func(context.Context) error { panic("oh no") })
		jobs.Wait()
	})
	if !strings.Contains(out, "panic in a job: oh no") {
		t.Errorf("the log is %q", out)
	}
}

func TestTooManyJobs(t *testing.T) {
	jobs, finish := &Jobs{}, make(chan struct{})
	for range maxJobs {
		jobs.Go(func(context.Context) error { <-finish; return nil })
	}
	ran := false
	job := func(context.Context) error { ran = true; return nil }
	if out := logged(t, func() { jobs.Go(job) }); !strings.Contains(out, "too many jobs") {
		t.Errorf("the log is %q", out)
	}
	close(finish)
	jobs.Wait()
	if ran {
		t.Error("the job ran, although there were too many")
	}
	jobs.Go(job)
	jobs.Wait()
	if !ran {
		t.Error("no job runs after the others have ended")
	}
}

func TestShowNewPassword(t *testing.T) {
	w := send("GET", "/reset-password?token=%22%3E%3Cscript%3E")
	if body := w.Body.String(); w.Code != http.StatusOK || !strings.Contains(body, `name="token" value="&#34;&gt;&lt;script&gt;"`) {
		t.Errorf("got %d %q", w.Code, body)
	}
	if w.Header().Get("Referrer-Policy") != "no-referrer" || w.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("header %v", w.Header())
	}
}

func TestChangePassword(t *testing.T) {
	tests := []struct {
		name, token, password string
		err                   error
		status                int
		body                  string
	}{
		{"right", "reset+dewi@mail.example", "battery staple", nil, http.StatusSeeOther, ""},
		{"short password", "reset+dewi@mail.example", "secret", nil, http.StatusUnprocessableEntity, `value="reset&#43;dewi@mail.example"`},
		{"wrong token", "reset", "battery staple", nil, http.StatusUnprocessableEntity, "This link no longer works"},
		{"no database", "reset+dewi@mail.example", "battery staple", errors.New("10.0.0.7"), http.StatusInternalServerError, "Something went wrong."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newApp(dewi)
			app.Resets.(*fakeResets).err = tt.err
			w := post(app, "/reset-password", url.Values{"token": {tt.token}, "password": {tt.password}})
			if body := w.Body.String(); w.Code != tt.status || !strings.Contains(body, tt.body) || strings.Contains(body, tt.password) {
				t.Errorf("got %d %q, want %d with %q", w.Code, body, tt.status, tt.body)
			}
			signedIn := post(app, "/sign-in", url.Values{"email": {"dewi@mail.example"}, "password": {"battery staple"}}).Code == http.StatusSeeOther
			if want := tt.status == http.StatusSeeOther; signedIn != want {
				t.Errorf("the new password works: %t, want %t", signedIn, want)
			}
		})
	}
}
