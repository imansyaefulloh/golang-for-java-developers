package main

import "fmt"

type Book struct {
	title string
	price int
}

// raise changes the caller's book.
func raise(b *Book, by int) {
	b.price += by
}

// sell changes the caller's number.
func sell(stock *int) {
	*stock--
}

func main() {
	novel := Book{title: "Monsoon", price: 80}
	raise(&novel, 10)
	fmt.Println("After raising:", novel.price)

	same := &novel // points to the same book
	same.price = 95
	fmt.Println("Second name:", novel.price)

	second := novel // a book of its own
	second.price = 20
	fmt.Println("Both:", novel.price, second.price)

	stock := 5
	sell(&stock)
	fmt.Println("In stock:", stock)

	var gift *Book
	fmt.Println("No gift yet:", gift == nil)
}
