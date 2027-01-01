package main

import (
	"cmp"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"example.com/pigura/internal/email"
	"example.com/pigura/internal/models"
	"example.com/pigura/internal/oauth"
)

// settings is everything that differs between your computer and a server.
type settings struct {
	Address   string // where the app waits for requests
	BaseURL   string // the address that visitors use
	Database  string
	PhotosDir string
	Mail      email.Sender
	OAuth     *oauth.Service // nil without one
}

// secure reports whether visitors use HTTPS, as they do on a server.
func (s settings) secure() bool { return strings.HasPrefix(s.BaseURL, "https://") }

// readSettings reads the environment. The error names every problem at once.
func readSettings(getenv func(string) string) (settings, error) {
	s := settings{
		Address:   cmp.Or(getenv("ADDRESS"), "localhost:4000"),
		BaseURL:   strings.TrimSuffix(cmp.Or(getenv("BASE_URL"), "http://localhost:4000"), "/"),
		Database:  cmp.Or(getenv("DATABASE_URL"), models.LocalDatabase),
		PhotosDir: cmp.Or(getenv("PHOTOS_DIR"), "uploads"),
	}
	var problems []error
	if base, err := url.Parse(s.BaseURL); err != nil || base.Host == "" || (base.Scheme != "http" && base.Scheme != "https") {
		problems = append(problems, fmt.Errorf("BASE_URL: %q isn't an address such as https://pigura.example", s.BaseURL))
	}
	if s.secure() {
		for _, name := range []string{"DATABASE_URL", "SMTP_SERVER"} {
			if getenv(name) == "" {
				problems = append(problems, fmt.Errorf("%s: a server has no default for it", name))
			}
		}
	}
	if address := getenv("PRACTICE_PROVIDER"); address != "" {
		s.OAuth = oauth.Practice(address, s.BaseURL)
		if s.secure() {
			problems = append(problems, errors.New("PRACTICE_PROVIDER: everybody can be anybody there, so it is only for your computer"))
		}
	}
	id, secret := getenv("GITHUB_CLIENT_ID"), getenv("GITHUB_CLIENT_SECRET")
	if id != "" && secret != "" {
		s.OAuth = oauth.GitHub(id, secret, s.BaseURL)
	} else if id != secret { // One of them is missing.
		problems = append(problems, errors.New("GITHUB_CLIENT_ID and GITHUB_CLIENT_SECRET must be set together"))
	}
	mail, err := email.FromEnvironment(getenv)
	if err != nil {
		problems = append(problems, err)
	}
	s.Mail = mail
	return s, errors.Join(problems...)
}
