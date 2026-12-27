package main

import (
	"fmt"
	"time"
)

type station struct {
	city    string
	delay   time.Duration
	celsius int
}

// ask sends its answer to a channel instead of returning it.
func ask(s station, answers chan<- string) {
	time.Sleep(s.delay) // a slow answer
	answers <- fmt.Sprintf("%s: %d °C", s.city, s.celsius)
}

func main() {
	stations := []station{
		{"Bandung", 400 * time.Millisecond, 24},
		{"Jakarta", 200 * time.Millisecond, 31},
		{"Malang", 300 * time.Millisecond, 22},
	}

	start := time.Now()
	answers := make(chan string)
	for _, s := range stations {
		go ask(s, answers) // starts, and doesn't wait
	}
	for range stations {
		fmt.Println(<-answers) // waits for the next answer
	}

	took := time.Since(start)
	fmt.Println("Below 900 ms:", took < 900*time.Millisecond)
}
