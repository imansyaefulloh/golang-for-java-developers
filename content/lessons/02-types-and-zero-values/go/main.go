package main

import "fmt"

func main() {
	meters := 12500
	minutes := 165
	var breaks int  // no value, so it is 0
	var note string // no value, so it is ""

	km := float64(meters) / 1000
	hours := float64(minutes) / 60
	fmt.Printf("Distance: %.1f km\n", km)
	fmt.Printf("Time: %.2f h\n", hours)
	fmt.Printf("Speed: %.1f km/h\n", km/hours)

	fmt.Println("Full kilometers:", int(km)) // cuts off .5
	fmt.Println("Breaks:", breaks)
	fmt.Printf("Note: %q\n", note) // %q adds quotes
}
