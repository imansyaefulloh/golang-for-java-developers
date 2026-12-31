package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/pigura/internal/testdb"
)

// listen returns a free port of this computer.
func listen(t *testing.T) net.Listener {
	t.Helper()
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	return listener
}

func TestRunFinishesRequests(t *testing.T) {
	s, err := readSettings(environment(map[string]string{"DATABASE_URL": testdb.Address(t), "PHOTOS_DIR": t.TempDir()}))
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	listener, done := listen(t), make(chan error, 1)
	go func() { done <- run(ctx, s, listener) }()
	address := "http://" + listener.Addr().String()
	if w, err := http.Get(address + "/health"); err != nil { // waits until the app has started
		t.Fatal(err)
	} else {
		w.Body.Close()
	}

	// The body of this form arrives in two parts. Between them, the app gets the order to stop.
	body, form := io.Pipe()
	answer := make(chan int, 1)
	go func() {
		r := httptest.NewRequest("POST", address+"/sign-in", body)
		r.RequestURI = ""
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Error(err)
			answer <- 0
			return
		}
		w.Body.Close()
		answer <- w.StatusCode
	}()
	if _, err := io.WriteString(form, "email=dewi%40mail.example"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond) // The app begins to read the form.
	stop()
	time.Sleep(100 * time.Millisecond)
	if _, err := io.WriteString(form, "&password=wrong"); err != nil {
		t.Fatal(err)
	}
	form.Close()

	if status := <-answer; status != http.StatusUnprocessableEntity {
		t.Errorf("the form got %d", status)
	}
	if err := <-done; err != nil {
		t.Errorf("run returned %v", err)
	}
	if _, err := http.Get(address + "/health"); err == nil {
		t.Error("the app still answers")
	}
}

func TestRunNeedsADatabase(t *testing.T) {
	s := settings{Database: "postgres://nobody@localhost:1/nothing"}
	if err := run(t.Context(), s, listen(t)); err == nil {
		t.Error("no error")
	}
}
