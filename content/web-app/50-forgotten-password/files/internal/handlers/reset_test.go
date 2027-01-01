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
