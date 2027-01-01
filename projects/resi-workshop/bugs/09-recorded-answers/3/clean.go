// Package clean removes secrets from requests before they are saved.
package clean

import (
	"net/http"
	"net/url"
)

// Header returns a copy of some headers in which no value of Authorization,
// Cookie and Set-Cookie can be read. All other headers stay as they are.
// The original doesn't change, because the request still needs it.
func Header(header http.Header) http.Header {
	safe := header.Clone()
	for _, name := range []string{"Authorization", "Cookie", "Set-Cookie"} {
		safe.Del(name)
	}
	return safe
}

// Address returns an address in which no value of the parameter "key" can be
// read. All other parameters, and the rest of the address, keep their meaning.
func Address(address string) (string, error) {
	u, err := url.Parse(address)
	if err != nil {
		return "", err
	}
	query := u.Query()
	if query.Has("key") {
		query = url.Values{"key": {"hidden"}}
	}
	u.RawQuery = query.Encode()
	return u.String(), nil
}
