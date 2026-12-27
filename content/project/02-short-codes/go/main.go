package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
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

func main() {
	seen := map[string]bool{}
	for range 1000 {
		seen[NewCode()] = true
	}
	fmt.Println("Length:", len(NewCode()))
	fmt.Println("Different codes:", len(seen), "of 1000")
}
