// Package shop sells tea.
package shop

import "fmt"

// Cart is what a customer wants to buy.
type Cart struct {
	Customer string
	total    int
}

// Add puts a product into the cart, if the shop has it.
func (c *Cart) Add(product string) {
	price, ok := prices[product]
	if !ok {
		fmt.Println("We don't sell", product)
		return
	}
	c.total += price
}

// Total returns the price of everything in the cart.
func (c *Cart) Total() int { return c.total }
