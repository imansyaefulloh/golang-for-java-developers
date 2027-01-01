// Package oauth asks other services who somebody is.
package oauth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"

	"example.com/pigura/internal/provider"
)

// Service is an OAuth provider that we know.
type Service struct {
	Name    string
	Config  oauth2.Config
	UserURL string // tells whose token it is
}

// Account is an account at a service.
type Account struct {
	ID   string // It stays the same.
	Name string // The person can change it.
}

// Practice returns the provider of cmd/provider.
func Practice(address, baseURL string) *Service {
	return &Service{
		Name: "Practice",
		Config: oauth2.Config{
			ClientID:     provider.ClientID,
			ClientSecret: provider.ClientSecret,
			Endpoint:     oauth2.Endpoint{AuthURL: address + "/authorize", TokenURL: address + "/token"},
			RedirectURL:  baseURL + "/oauth/callback",
		},
		UserURL: address + "/user",
	}
}

// GitHub returns the service of GitHub. The id and the secret come from its settings for developers.
func GitHub(id, secret, baseURL string) *Service {
	return &Service{
		Name: "GitHub",
		Config: oauth2.Config{
			ClientID:     id,
			ClientSecret: secret,
			Endpoint:     github.Endpoint,
			RedirectURL:  baseURL + "/oauth/callback",
			// Without scopes, the token can read only what is public.
		},
		UserURL: "https://api.github.com/user",
	}
}

// Address returns where the browser has to go. The service sends the state back, and gets only a hash of the verifier.
func (s *Service) Address(state, verifier string) string {
	return s.Config.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier))
}

// Account exchanges the code for a token, and asks whose it is. Then it forgets the token.
func (s *Service) Account(ctx context.Context, code, verifier string) (Account, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	token, err := s.Config.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return Account{}, fmt.Errorf("exchange the code: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, "GET", s.UserURL, nil)
	if err != nil {
		return Account{}, err
	}
	resp, err := s.Config.Client(ctx, token).Do(req)
	if err != nil {
		return Account{}, fmt.Errorf("ask for the account: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Account{}, fmt.Errorf("ask for the account: %s", resp.Status)
	}
	var user struct {
		ID    json.Number `json:"id"`
		Login string      `json:"login"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&user); err != nil {
		return Account{}, fmt.Errorf("read the account: %w", err)
	}
	if user.ID == "" || user.Login == "" {
		return Account{}, errors.New("the account has no number or no name")
	}
	return Account{user.ID.String(), user.Login}, nil
}
