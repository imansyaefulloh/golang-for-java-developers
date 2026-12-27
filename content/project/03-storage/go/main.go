package main

import (
	"fmt"
	"sync"
)

func main() {
	var store Store = NewMemoryStore()
	if err := store.Add("k3X9aQz", "https://go.dev/doc"); err != nil {
		fmt.Println("First add:", err)
	}
	fmt.Println("Second add:", store.Add("k3X9aQz", "https://go.dev"))
	_, err := store.Visit("missing")
	fmt.Println("Unknown code:", err)

	var wg sync.WaitGroup
	for range 99 {
		wg.Go(func() { store.Visit("k3X9aQz") })
	}
	wg.Wait()
	link, _ := store.Visit("k3X9aQz")
	fmt.Println(link.URL, "has", link.Visits, "visits")
}
