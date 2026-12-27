package main

import (
	"errors"
	"net/url"
	"unicode/utf8"
)

const maxURLLength = 2048

// CheckURL returns an error if the app doesn't shorten this URL. The error's
// text is for the user.
func CheckURL(raw string) error {
	if raw == "" {
		return errors.New("url is missing")
	}
	if utf8.RuneCountInString(raw) > maxURLLength {
		return errors.New("url is longer than 2048 characters")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return errors.New("url can't be read")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("url must start with http:// or https://")
	}
	if u.Hostname() == "" {
		return errors.New("url has no host")
	}
	return nil
}
