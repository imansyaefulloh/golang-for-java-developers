package main

import "fmt"

const (
	cinema      = "Moonlight Cinema"
	ticketPrice = 12
)

func main() {
	customer := "Dewi" // The type is known, as with Java's var.
	tickets := 3
	var paid bool // It starts as false.

	total := tickets * ticketPrice

	fmt.Println("Welcome to", cinema)
	fmt.Printf("%s booked %d tickets for %d euros\n",
		customer, tickets, total)
	fmt.Println("Paid:", paid)
}
