package main

import (
	crypto "crypto/rand"
	"fmt"
	"math/rand/v2"
	"time"
)

// weakToken depends only on the time.
func weakToken(second int64) string {
	r := rand.New(rand.NewPCG(uint64(second), 0))
	return fmt.Sprintf("%016x", r.Uint64())
}

func main() {
	signedIn := time.Date(2026, 5, 4, 9, 30, 12, 0, time.UTC)
	secret := weakToken(signedIn.Unix())

	// Somebody knows only the minute.
	start := signedIn.Truncate(time.Minute).Unix()
	for i := range int64(60) {
		if weakToken(start+i) == secret {
			fmt.Println("weak token after", i+1, "guesses")
		}
	}

	a, b := crypto.Text(), crypto.Text()
	fmt.Println("strong tokens are equal:", a == b)
	fmt.Println("at least 26 characters:", len(a) >= 26)
}
