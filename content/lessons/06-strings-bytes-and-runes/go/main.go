package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func main() {
	sign := "Café 🍰"

	fmt.Println("Bytes:", len(sign))
	fmt.Println("Characters:", utf8.RuneCountInString(sign))
	fmt.Println("Capitals:", strings.ToUpper(sign))

	for _, r := range sign {
		if size := utf8.RuneLen(r); size > 1 {
			fmt.Println(string(r), "needs", size, "bytes")
		}
	}

	word, _, _ := strings.Cut(sign, " ")
	fmt.Println("First word:", word)
	fmt.Println("A café?", word == "Café")
}
