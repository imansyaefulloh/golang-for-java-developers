package main

import (
	"fmt"

	"program/shop"
)

func main() {
	cart := shop.Cart{Customer: "Rani"}
	cart.Add("green tea")
	cart.Add("black tea")
	cart.Add("coffee")

	fmt.Println(cart.Customer, "pays", cart.Total())
}
