package handlers

import (
	"log"
	"net/http"
)

// logRequests returns a handler that logs each request and passes it on to next.
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %q", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
