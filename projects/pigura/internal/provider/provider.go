// Package provider is a small OAuth provider to practice with. It knows two people, and asks nobody for a password.
package provider

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"html/template"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// The provider knows only one app.
const (
	ClientID     = "pigura"
	ClientSecret = "practice"
)

// people have the numbers of their accounts at the provider.
var people = map[string]int{"dewi": 501, "budi": 502}

// grant is what somebody has allowed.
type grant struct {
	login     string
	challenge string
	ends      time.Time
}

// Provider remembers what people have allowed.
type Provider struct {
	redirectURL string
	mu          sync.Mutex
	codes       map[string]grant
	tokens      map[string]string // the login by the token
}

// New returns a provider for the app that waits for its answers at redirectURL.
func New(redirectURL string) *Provider {
	return &Provider{redirectURL: redirectURL, codes: map[string]grant{}, tokens: map[string]string{}}
}

// Routes returns the four routes of the provider.
func (p *Provider) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /authorize", p.ask)
	mux.HandleFunc("POST /authorize", p.allow)
	mux.HandleFunc("POST /token", p.exchange)
	mux.HandleFunc("GET /user", p.showUser)
	return mux
}

var question = template.Must(template.New("").Parse(`<!doctype html>
<html lang="en">
<title>Practice provider</title>
<h1>Practice provider</h1>
<p>Pigura wants to know who you are. Who are you?</p>
<form method="post">
  <button name="login" value="dewi">Dewi, allow it</button>
  <button name="login" value="budi">Budi, allow it</button>
  <button name="login" value="">Cancel</button>
</form>
</html>
`))

// known reports whether the app in the address is the one that we know.
func (p *Provider) known(q url.Values) bool {
	return q.Get("client_id") == ClientID && q.Get("redirect_uri") == p.redirectURL &&
		q.Get("response_type") == "code" && q.Get("code_challenge_method") == "S256"
}

// ask is step 1: the browser comes from the app.
func (p *Provider) ask(w http.ResponseWriter, r *http.Request) {
	if !p.known(r.URL.Query()) {
		http.Error(w, "unknown app", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = question.Execute(w, nil)
}

// allow is step 2: the browser goes back to the app, with a code.
func (p *Provider) allow(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if !p.known(q) {
		http.Error(w, "unknown app", http.StatusBadRequest)
		return
	}
	answer := url.Values{"state": {q.Get("state")}}
	login := r.PostFormValue("login")
	if people[login] == 0 {
		answer.Set("error", "access_denied")
	} else {
		code := rand.Text()
		p.mu.Lock()
		p.codes[code] = grant{login, q.Get("code_challenge"), time.Now().Add(time.Minute)}
		p.mu.Unlock()
		answer.Set("code", code)
	}
	http.Redirect(w, r, p.redirectURL+"?"+answer.Encode(), http.StatusSeeOther)
}

// exchange is step 3: the app itself comes, with the code and its secrets, and gets a token.
func (p *Provider) exchange(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	defer p.mu.Unlock()
	code := r.PostFormValue("code")
	allowed, ok := p.codes[code]
	delete(p.codes, code) // It works only once.
	id, secret, _ := r.BasicAuth()
	hash := sha256.Sum256([]byte(r.PostFormValue("code_verifier")))
	if !ok || time.Now().After(allowed.ends) || id != ClientID || secret != ClientSecret ||
		base64.RawURLEncoding.EncodeToString(hash[:]) != allowed.challenge {
		answer(w, http.StatusBadRequest, map[string]any{"error": "invalid_grant"})
		return
	}
	token := rand.Text()
	p.tokens[token] = allowed.login
	answer(w, http.StatusOK, map[string]any{"access_token": token, "token_type": "bearer"})
}

// showUser is step 4: the app asks with the token who the person is.
func (p *Provider) showUser(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for token, login := range p.tokens {
		if r.Header.Get("Authorization") == "Bearer "+token {
			answer(w, http.StatusOK, map[string]any{"id": people[login], "login": login})
			return
		}
	}
	answer(w, http.StatusUnauthorized, map[string]any{"error": "invalid_token"})
}

func answer(w http.ResponseWriter, status int, data map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
