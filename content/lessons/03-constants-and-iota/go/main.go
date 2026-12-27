package main

import "fmt"

const basePrice = 2.5 // euros

// Size is the size of a cup.
type Size int

const (
	Small  Size = iota // 0
	Medium             // 1
	Large              // 2
)

func name(s Size) string {
	switch s {
	case Small:
		return "small"
	case Medium:
		return "medium"
	case Large:
		return "large"
	}
	return "unknown"
}

func main() {
	for size := Small; size <= Large; size++ {
		price := basePrice + 0.5*float64(size)
		fmt.Printf("%s: %.2f euros\n", name(size), price)
	}

	const cups = 10 // has no fixed type
	var stamps int = cups + 1
	fmt.Println("Stamps on the card:", stamps)
	fmt.Printf("Ten small: %.2f euros\n", cups*basePrice)
}
