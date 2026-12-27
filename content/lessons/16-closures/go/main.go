package main

import (
	"fmt"
	"slices"
)

// tickets returns a function that hands out numbers.
func tickets(counter string) func() string {
	n := 0
	return func() string {
		n++ // changes the variable above
		return fmt.Sprintf("%s%d", counter, n)
	}
}

func main() {
	next, nextVIP := tickets("A"), tickets("VIP-")
	fmt.Println(next(), next(), nextVIP(), next())

	names := []string{"Putri", "Al", "Dewi"}
	slices.SortFunc(names, func(a, b string) int {
		return len(a) - len(b)
	})
	fmt.Println("By length:", names)

	limit := 4
	short := slices.DeleteFunc(names, func(name string) bool {
		return len(name) > limit
	})
	fmt.Println("Short enough:", short)
}
