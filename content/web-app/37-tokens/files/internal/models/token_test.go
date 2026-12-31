package models

import (
	"bytes"
	"testing"
)

func TestTokens(t *testing.T) {
	seen := map[string]bool{}
	for range 1000 {
		token, hash := newToken()
		if len(token) < 26 || seen[token] {
			t.Fatalf("token %q is too short or not new", token)
		}
		seen[token] = true
		if !bytes.Equal(hash, hashToken(token)) || bytes.Contains(hash, []byte(token)) {
			t.Fatalf("token %q has the hash %x", token, hash)
		}
	}
}
