package main

import "fmt"

func main() {
	var all [][]byte
	for {
		block := make([]byte, 10_000_000)
		for i := range block {
			block[i] = 1
		}
		all = append(all, block)
		fmt.Println(len(all)*10, "MB")
	}
}
