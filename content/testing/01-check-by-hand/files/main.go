package main

import (
	"fmt"
	"os"
	"strings"
)

// valid reports whether a text looks like a tracking
// number: RSI and nine digits.
func valid(number string) bool {
	digits, found := strings.CutPrefix(number, "RSI")
	if !found || len(digits) != 9 {
		return false
	}
	for _, c := range digits {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

var failed bool

func check(number string, want bool) {
	got := valid(number)
	if got != want {
		fmt.Printf("WRONG valid(%q) = %t, want %t\n",
			number, got, want)
		failed = true
		return
	}
	fmt.Printf("ok    valid(%q) = %t\n", number, got)
}

func main() {
	check("RSI123456782", true)
	check("ABC123456782", false)
	check("RSI1234", false)
	check("RSI12345678x", false)
	if failed {
		os.Exit(1)
	}
	fmt.Println("all checks passed")
}
