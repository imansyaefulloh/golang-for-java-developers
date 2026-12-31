// Command provider starts the OAuth provider to practice with.
package main

import (
	"fmt"
	"log"
	"net/http"

	"example.com/pigura/internal/provider"
)

func main() {
	p := provider.New("http://localhost:4000/oauth/callback")
	fmt.Println("The provider runs at http://localhost:4001")
	log.Fatal(http.ListenAndServe("localhost:4001", p.Routes()))
}
