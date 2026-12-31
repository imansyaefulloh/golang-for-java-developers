package models

import (
	"crypto/rand"
	"crypto/sha256"
)

// newToken returns a secret for a browser, and the hash that the database may store.
func newToken() (token string, hash []byte) {
	token = rand.Text()
	return token, hashToken(token)
}

// hashToken returns the hash of a token that a browser has sent.
func hashToken(token string) []byte {
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}
