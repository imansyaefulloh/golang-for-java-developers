package main

import "fmt"

// bake puts loaves on the shelf, and closes it at the end.
func bake(loaves int, shelf chan<- string) {
	defer close(shelf)
	for i := range loaves {
		shelf <- fmt.Sprintf("loaf %d", i+1) // waits if full
	}
}

func main() {
	shelf := make(chan string, 2) // room for two
	fmt.Println("Places on the shelf:", cap(shelf))

	go bake(5, shelf)

	sold := 0
	for loaf := range shelf { // ends when closed and empty
		fmt.Println("Sold", loaf)
		sold++
	}
	fmt.Println("The bakery closes after", sold)
}
