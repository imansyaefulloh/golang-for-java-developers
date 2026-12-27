package main

import (
	"fmt"
	"os"
)

func main() {
	file, err := os.Create("/tmp/big")
	if err != nil {
		panic(err)
	}
	block := make([]byte, 10_000_000)
	for i := 1; ; i++ {
		if _, err := file.Write(block); err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(i*10, "MB")
	}
}
