package main

import (
	"crypto/pbkdf2"
	"crypto/sha256"
	"fmt"
	"log"
)

// slow does the same work 200,000 times.
func slow(password, salt string) string {
	hash, err := pbkdf2.Key(sha256.New,
		password, []byte(salt), 200_000, 8)
	if err != nil {
		log.Fatal(err)
	}
	return fmt.Sprintf("%x", hash)
}

func main() {
	users := []struct{ name, password, salt string }{
		{"dewi", "sunshine", "k3X9"},
		{"budi", "sunshine", "p7Qa"},
		{"citra", "Sunshine", "m2Zt"},
	}
	fmt.Println("SHA-256, the start of it")
	for _, u := range users {
		hash := sha256.Sum256([]byte(u.password))
		fmt.Printf("%-6s%x\n", u.name, hash[:8])
	}
	fmt.Println("Slow, with a salt")
	for _, u := range users {
		hash := slow(u.password, u.salt)
		fmt.Printf("%-6s%s\n", u.name, hash)
	}

	fmt.Println("Guessing the first hash")
	stolen := sha256.Sum256([]byte(users[0].password))
	for _, guess := range []string{"123456", "sunshine"} {
		if sha256.Sum256([]byte(guess)) == stolen {
			fmt.Println("the password is", guess)
		}
	}
}
