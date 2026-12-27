package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	answers := []string{
		"mango", "vanilla", "mango",
		"coconut", "vanilla", "mango",
	}

	votes := map[string]int{}
	for _, flavor := range answers {
		votes[flavor]++ // a missing key counts as 0
	}

	for _, flavor := range slices.Sorted(maps.Keys(votes)) {
		fmt.Println(flavor, votes[flavor])
	}

	if _, ok := votes["durian"]; !ok {
		fmt.Println("nobody chose durian")
	}

	delete(votes, "coconut")
	fmt.Println("Flavors left:", len(votes))
}
