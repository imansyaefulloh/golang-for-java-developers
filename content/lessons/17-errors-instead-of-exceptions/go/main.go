package main

import (
	"fmt"
	"strconv"
)

func parseAge(text string) (int, error) {
	age, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("%q is not a number", text)
	}
	if age < 0 || age > 130 {
		return 0, fmt.Errorf("%d is not a possible age", age)
	}
	return age, nil // nil means that there is no error.
}

func main() {
	for _, text := range []string{"42", "abc", "-5"} {
		age, err := parseAge(text)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}
		fmt.Println("Age:", age)
	}
}
