package main

import (
	"fmt"
	"time"
)

// call asks a taxi company. The answer comes later.
func call(company string, delay time.Duration) <-chan string {
	answer := make(chan string, 1)
	go func() {
		time.Sleep(delay)
		answer <- company
	}()
	return answer
}

// order takes the first answer, but doesn't wait forever.
func order(blue, green time.Duration) {
	select {
	case company := <-call("Blue", blue):
		fmt.Println(company, "is coming")
	case company := <-call("Green", green):
		fmt.Println(company, "is coming")
	case <-time.After(500 * time.Millisecond):
		fmt.Println("Nobody answers, so we walk")
	}
}

func main() {
	order(100*time.Millisecond, 300*time.Millisecond)
	order(400*time.Millisecond, 200*time.Millisecond)
	order(900*time.Millisecond, 800*time.Millisecond)
}
