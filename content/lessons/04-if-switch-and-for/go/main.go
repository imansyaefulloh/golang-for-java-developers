package main

import "fmt"

func main() {
	for hour := 6; hour <= 22; hour += 4 {
		menu := "cake"
		switch { // the first true case wins
		case hour < 8 || hour >= 20:
			menu = "closed"
		case hour < 12:
			menu = "breakfast"
		case hour < 15:
			menu = "lunch"
		}
		fmt.Printf("%d:00 %s\n", hour, menu)
	}

	day := "Sunday"
	switch day {
	case "Saturday", "Sunday":
		fmt.Println(day, "has live music")
	default:
		fmt.Println(day, "is quiet")
	}

	guests, tables := 18, 0
	for guests >= 4 { // Go's "while"
		guests -= 4
		tables++
	}
	fmt.Println("Full tables:", tables)
	if rest := 4 - guests; rest < 4 {
		fmt.Println("Free seats at one:", rest)
	}
}
