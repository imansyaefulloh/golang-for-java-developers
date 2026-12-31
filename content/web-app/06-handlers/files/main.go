package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	fmt.Println("Pigura runs at http://localhost:4000")
	log.Fatal(http.ListenAndServe("localhost:4000", logRequests(http.HandlerFunc(route))))
}

// route passes a request on to the handler for its path.
func route(w http.ResponseWriter, r *http.Request) {
	find(r.URL.Path).ServeHTTP(w, r)
}

func find(path string) http.Handler {
	switch path {
	case "/":
		return home
	case "/contact":
		return contact
	case "/request":
		return http.HandlerFunc(showRequest)
	default:
		return notFound
	}
}
