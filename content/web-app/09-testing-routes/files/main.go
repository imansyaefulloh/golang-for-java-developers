package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	fmt.Println("Pigura runs at http://localhost:4000")
	log.Fatal(http.ListenAndServe("localhost:4000", newRouter()))
}
