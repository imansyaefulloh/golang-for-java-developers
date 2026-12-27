package main

import "fmt"

func main() {
	urls := []string{
		"https://go.dev/doc",
		"go.dev/doc",
		"javascript:alert(1)",
		"https:///doc",
		"",
	}
	for _, url := range urls {
		if err := CheckURL(url); err != nil {
			fmt.Printf("refused  %s: %v\n", url, err)
			continue
		}
		fmt.Printf("ok       %s\n", url)
	}
}
