package main

import "fmt"

const (
	cinema      = "Moonlight Cinema"
	ticketPrice = 12
)

func main() {
	customer := "Dewi" // Like Java's var.
	tickets := 3
	var paid bool // It starts as false.

	total := tickets * ticketPrice

	fmt.Println("Welcome to", cinema)
	fmt.Printf("%s: %d tickets for %d euros\n",
		customer, tickets, total)
	fmt.Println("Paid:", paid)
}
