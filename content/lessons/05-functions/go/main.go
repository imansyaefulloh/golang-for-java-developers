package main

import "fmt"

// sum adds any number of prices.
func sum(prices ...int) int {
	total := 0
	for _, price := range prices {
		total += price
	}
	return total
}

// split returns what each person pays and what is left over.
func split(total, n int) (int, int) {
	return total / n, total % n
}

func main() {
	total := sum(12, 19, 8, 24)
	fmt.Println("Total:", total)

	share, rest := split(total, 4)
	fmt.Println("Four pay", share)
	fmt.Println("Left over:", rest)

	share, _ = split(total, 3) // the rest isn't needed
	fmt.Println("Three pay", share)
}
