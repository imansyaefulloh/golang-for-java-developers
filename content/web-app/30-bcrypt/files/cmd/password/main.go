// Command password makes and checks hashes. It reads the password from the input.
package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"time"

	"example.com/pigura/internal/models"
)

func main() {
	log.SetFlags(0)
	args := os.Args[1:]
	if len(args) == 0 || args[0] != "hash" && (args[0] != "check" || len(args) != 2) {
		log.Fatal("Use: password hash, or: password check '<hash>'")
	}
	fmt.Print("Password: ")
	input := bufio.NewScanner(os.Stdin)
	input.Scan()
	if err := input.Err(); err != nil {
		log.Fatal(err)
	}

	start := time.Now()
	if args[0] == "hash" {
		hash, err := models.HashPassword(input.Text())
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(hash)
	} else {
		ok, err := models.CheckPassword(args[1], input.Text())
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("The password is right:", ok)
	}
	fmt.Println("This took", time.Since(start).Round(time.Millisecond))
}
