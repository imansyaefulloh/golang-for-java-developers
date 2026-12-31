package download

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

func TestPublic(t *testing.T) {
	tests := map[string]bool{
		"93.184.215.14:443":           true,
		"93.184.215.14:80":            true,
		"[2606:4700:4700::1111]:443":  true,
		"93.184.215.14:5432":          false,
		"127.0.0.1:80":                false,
		"127.8.8.8:80":                false,
		"0.0.0.0:80":                  false,
		"10.0.0.7:80":                 false,
		"172.17.0.1:80":               false,
		"192.168.1.1:80":              false,
		"100.64.0.1:80":               false,
		"169.254.169.254:80":          false,
		"255.255.255.255:80":          false,
		"[::]:80":                     false,
		"[::1]:80":                    false,
		"[::ffff:127.0.0.1]:80":       false,
		"[::ffff:169.254.169.254]:80": false,
		"[64:ff9b::a9fe:a9fe]:80":     false,
		"[2002:7f00:1::]:80":          false,
		"[fd00::1]:80":                false,
		"[fe80::1%eth0]:80":           false,
		"[ff02::1]:80":                false,
	}
	for address, want := range tests {
		if got := Public(netip.MustParseAddrPort(address)); got != want {
			t.Errorf("%s: got %t, want %t", address, got, want)
		}
	}
}

func everybody(netip.AddrPort) bool { return true }

// serve starts a web server on this computer.
func serve(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}

func TestOpen(t *testing.T) {
	server := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/moved" {
			http.Redirect(w, r, "/file", http.StatusFound)
			return
		}
		_, _ = io.WriteString(w, "a file")
	})
	for _, path := range []string{"/file", "/moved"} {
		file, err := New(everybody).Open(t.Context(), server.URL+path)
		if err != nil {
			t.Fatal(err)
		}
		if content, err := io.ReadAll(file); string(content) != "a file" || err != nil {
			t.Errorf("%s: got %q and error %v", path, content, err)
		}
		file.Close()
	}
}

func TestOpenNeverReachesOurNetwork(t *testing.T) {
	reached := false
	secret := serve(t, func(http.ResponseWriter, *http.Request) { reached = true })
	port := secret.URL[strings.LastIndex(secret.URL, ":"):]
	// Every port is allowed here, so that only the address can stop the client.
	client := New(func(target netip.AddrPort) bool { return Public(netip.AddrPortFrom(target.Addr(), 80)) })
	for _, host := range []string{"127.0.0.1", "localhost", "[::1]", "[::ffff:127.0.0.1]", "0.0.0.0", "2130706433", "127.1"} {
		if _, err := client.Open(t.Context(), "http://"+host+port); !errors.Is(err, ErrFailed) {
			t.Errorf("%s: error %v", host, err)
		}
	}
	if reached {
		t.Error("the client has reached the server")
	}
}

func TestOpenChecksRedirects(t *testing.T) {
	reached := false
	secret := serve(t, func(http.ResponseWriter, *http.Request) { reached = true })
	outside := serve(t, func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, secret.URL, http.StatusFound) })
	client := New(func(target netip.AddrPort) bool { return "http://"+target.String() != secret.URL })
	if _, err := client.Open(t.Context(), outside.URL); !errors.Is(err, ErrFailed) || reached {
		t.Errorf("error %v, reached: %t", err, reached)
	}
}

func TestOpenFails(t *testing.T) {
	server := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/loop" {
			http.Redirect(w, r, "/loop", http.StatusFound)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})
	user := strings.Replace(server.URL, "http://", "http://dewi:secret@", 1)
	for _, address := range []string{"", "boat.jpg", "/etc/passwd", "file:///etc/passwd", "ftp://mail.example/boat.jpg", "http://", "http://a b", user, server.URL, server.URL + "/loop"} {
		_, err := New(everybody).Open(t.Context(), address)
		if !errors.Is(err, ErrFailed) {
			t.Errorf("%q: error %v", address, err)
		} else if strings.Contains(err.Error(), "secret") {
			t.Errorf("the error has the password: %v", err)
		}
	}
}

func TestReadFails(t *testing.T) {
	server := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "100")
		_, _ = io.WriteString(w, "not everything")
	})
	file, err := New(everybody).Open(t.Context(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := io.ReadAll(file); !errors.Is(err, ErrFailed) {
		t.Errorf("error %v", err)
	}
}
