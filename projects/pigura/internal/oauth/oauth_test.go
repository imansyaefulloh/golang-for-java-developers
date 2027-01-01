package oauth

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"example.com/pigura/internal/provider"
)

// start returns a service that belongs to a provider of this test.
func start(t *testing.T) *Service {
	t.Helper()
	server := httptest.NewServer(provider.New("http://pigura.test/oauth/callback").Routes())
	t.Cleanup(server.Close)
	return Practice(server.URL, "http://pigura.test")
}

// allow does what a person does in the browser, and returns what the app gets back.
func allow(t *testing.T, address, login string) url.Values {
	t.Helper()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	w, err := client.PostForm(address, url.Values{"login": {login}})
	if err != nil {
		t.Fatal(err)
	}
	defer w.Body.Close()
	to, err := w.Location()
	if err != nil || !strings.HasPrefix(to.String(), "http://pigura.test/oauth/callback?") {
		t.Fatalf("got %s to %v, error %v", w.Status, to, err)
	}
	return to.Query()
}

func TestAccount(t *testing.T) {
	s := start(t)
	answer := allow(t, s.Address("state-1", "a-long-verifier"), "dewi")
	if answer.Get("state") != "state-1" {
		t.Errorf("the state is %q", answer.Get("state"))
	}
	account, err := s.Account(t.Context(), answer.Get("code"), "a-long-verifier")
	if err != nil || account != (Account{"501", "dewi"}) {
		t.Errorf("got %+v and error %v", account, err)
	}
	if _, err := s.Account(t.Context(), answer.Get("code"), "a-long-verifier"); err == nil {
		t.Error("the code works twice")
	}
}

func TestStolenCodeIsWorthless(t *testing.T) {
	s := start(t)
	code := allow(t, s.Address("state-1", "a-long-verifier"), "dewi").Get("code")
	if _, err := s.Account(t.Context(), code, "a-guess"); err == nil {
		t.Error("the code works without the verifier")
	}

	code = allow(t, s.Address("state-1", "a-long-verifier"), "dewi").Get("code")
	s.Config.ClientSecret = "a guess"
	if _, err := s.Account(t.Context(), code, "a-long-verifier"); err == nil {
		t.Error("the code works without the secret of the app")
	}
}

func TestProviderSendsNobodyElsewhere(t *testing.T) {
	s := start(t)
	s.Config.RedirectURL = "http://evil.test/"
	resp, err := http.Get(s.Address("state-1", "a-long-verifier"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("got %s", resp.Status)
	}
}

func TestGitHub(t *testing.T) {
	address, err := url.Parse(GitHub("id-1", "secret-1", "https://pigura.example").Address("state-1", "a-long-verifier"))
	if err != nil {
		t.Fatal(err)
	}
	q := address.Query()
	if address.Host != "github.com" || q.Get("client_id") != "id-1" || q.Get("redirect_uri") != "https://pigura.example/oauth/callback" || q.Has("scope") {
		t.Errorf("the address is %s", address)
	}
	if strings.Contains(address.String(), "secret-1") || strings.Contains(address.String(), "a-long-verifier") {
		t.Errorf("the address has a secret: %s", address)
	}
}

func TestStrangeAccounts(t *testing.T) {
	for _, body := range []string{"{}", `{"id": 7}`, `{"login": "dewi"}`, "<html>"} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.URL.Path == "/token" {
				body := `{"access_token": "t", "token_type": "bearer"}`
				_, _ = w.Write([]byte(body))
				return
			}
			_, _ = w.Write([]byte(body))
		}))
		if account, err := Practice(server.URL, "").Account(t.Context(), "code", "verifier"); err == nil {
			t.Errorf("%s: got %+v", body, account)
		}
		server.Close()
	}
}
