package main

import "fmt"

// Delivery is anything that can name a price.
type Delivery interface {
	Price(km int) int
}

type Bike struct{}

func (Bike) Price(km int) int { return 2 + km }
func (Bike) String() string   { return "bike" }

type Post struct {
	stamp int
}

func (p Post) Price(int) int { return p.stamp }
func (Post) String() string  { return "post" }

func cheapest(km int, options []Delivery) Delivery {
	best := options[0]
	for _, option := range options[1:] {
		if option.Price(km) < best.Price(km) {
			best = option
		}
	}
	return best
}

func main() {
	options := []Delivery{Bike{}, Post{stamp: 9}}
	for _, km := range []int{3, 12} {
		best := cheapest(km, options)
		fmt.Println(km, "km by", best, "for", best.Price(km))
	}
}
