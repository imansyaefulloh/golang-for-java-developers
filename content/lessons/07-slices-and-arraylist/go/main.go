package main

import "fmt"

func main() {
	steps := []int{4200, 8100, 6500, 9000, 7300, 3900}
	steps = append(steps, 10200, 5600)

	days := len(steps)
	lastWeek := steps[days-7:] // up to the end

	total := 0
	for _, day := range lastWeek { // _ ignores the index
		total += day
	}

	fmt.Println("Days recorded:", days)
	fmt.Println("Last week:", lastWeek)
	fmt.Println("Average:", total/7)
}
