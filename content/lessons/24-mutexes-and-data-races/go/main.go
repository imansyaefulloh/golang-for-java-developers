package main

import (
	"fmt"
	"runtime"
	"sync"
)

// Counter counts visitors. Many goroutines can use it.
type Counter struct {
	mu    sync.Mutex // protects total
	total int
}

func (c *Counter) Add() {
	c.mu.Lock()
	defer c.mu.Unlock()
	before := c.total
	runtime.Gosched() // lets others go first
	c.total = before + 1
}

func (c *Counter) Total() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.total
}

func main() {
	var counter Counter
	var doors sync.WaitGroup
	for range 4 {
		doors.Go(func() {
			for range 1000 {
				counter.Add()
			}
		})
	}
	doors.Wait()
	fmt.Println("Visitors:", counter.Total())
}
