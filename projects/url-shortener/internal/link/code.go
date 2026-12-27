package link

import (
	"crypto/rand"
	"math/big"
	"strings"
)

const (
	letters    = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	codeLength = 7
)

// NewCode returns a random code, such as k3X9aQz.
func NewCode() string {
	code := make([]byte, codeLength)
	for i := range code {
		// The error is always nil: crypto/rand stops the program instead.
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(letters))))
		code[i] = letters[n.Int64()]
	}
	return string(code)
}

// IsCode reports whether a text could be a code. The app needn't search for others.
func IsCode(text string) bool {
	return len(text) == codeLength && strings.Trim(text, letters) == ""
}
