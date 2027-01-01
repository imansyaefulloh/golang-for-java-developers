package main

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
)

// settings returns what run needs. Nobody answers at these addresses.
func settings() map[string]string {
	return map[string]string{
		"ADDR":          "127.0.0.1:0", // The system chooses a free port.
		"DATABASE_URL":  "postgres://127.0.0.1:1/none",
		"COURIER_URL":   "http://127.0.0.1:1",
		"COURIER_KEY":   "test-key",
		"SHOP_PASSWORD": "test",
		"PRINTER":       "no-printer",
	}
}

func TestRunNeedsSettings(t *testing.T) {
	for name := range settings() {
		if name == "ADDR" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			s := settings()
			delete(s, name)
			err := run(t.Context(), func(name string) string { return s[name] }, io.Discard)
			if want := name + " is not set"; err == nil || err.Error() != want {
				t.Errorf("error %v, want %q", err, want)
			}
		})
	}
}

func TestRunWithoutDatabase(t *testing.T) {
	err := run(t.Context(), func(name string) string { return settings()[name] }, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "prepare the database") {
		t.Errorf("error %v, want one about the database", err)
	}
}

func TestRun(t *testing.T) {
	t.Parallel()
	s := settings()
	s["DATABASE_URL"] = testDatabase(t)
	address, stop := startShop(t, s)

	response, err := http.Get(address)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusUnauthorized {
		t.Errorf("without a password: status %d, want %d", response.StatusCode, http.StatusUnauthorized)
	}

	if err := stop(); err != nil {
		t.Errorf("the end: %v", err)
	}
	if _, err := http.Get(address); err == nil {
		t.Error("the shop still answers after its end")
	}
}

func TestRunPortInUse(t *testing.T) {
	t.Parallel()
	s := settings()
	s["DATABASE_URL"] = testDatabase(t)
	other, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	s["ADDR"] = other.Addr().String()
	if err := run(t.Context(), func(name string) string { return s[name] }, io.Discard); err == nil {
		t.Error("no error, although another program uses the port")
	}
}

// startShop runs the program until the test calls stop, or ends. A second stop
// returns the same as the first one.
func startShop(t *testing.T, settings map[string]string) (address string, stop func() error) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	out, in := io.Pipe()
	ended := make(chan error, 1)
	go func() {
		err := run(ctx, func(name string) string { return settings[name] }, in)
		in.CloseWithError(io.EOF) // If run ended early, nobody waits for its address.
		ended <- err
	}()
	stop = sync.OnceValue(func() error {
		cancel()
		return <-ended
	})
	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatalf("the shop didn't start: %v", stop())
	}
	t.Cleanup(func() { // Otherwise, its database could disappear first.
		if err := stop(); err != nil {
			t.Errorf("the end of the shop: %v", err)
		}
	})
	return strings.TrimSpace(strings.TrimPrefix(line, "The shop is at ")), stop
}
