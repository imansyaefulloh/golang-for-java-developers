package clean

import (
	"net/http"
	"net/url"
	"strings"
)

// Header returns a copy of some headers without secrets.
func Header(header http.Header) http.Header {
	safe := http.Header{}
	for name, values := range header {
		for _, value := range values {
			switch strings.ToLower(name) {
			case "authorization", "cookie", "set-cookie":
				value = "***"
			}
			safe[name] = append(safe[name], value)
		}
	}
	return safe
}

// Address returns an address without the value of the parameter "key".
func Address(address string) (string, error) {
	u, err := url.Parse(address)
	if err != nil {
		return "", err
	}
	query := u.Query()
	query.Del("key")
	u.RawQuery = query.Encode()
	return u.String(), nil
}
