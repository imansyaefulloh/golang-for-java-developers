package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func route(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/":
		fmt.Fprint(w, "Pigura")
	case "/contact":
		fmt.Fprint(w, "Write to us")
	default:
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, "Page not found")
	}
}

func main() {
	paths := []string{
		"/", "/contact", "/contact?from=home",
		"/Contact", "/contact/", "/nope",
	}
	for _, path := range paths {
		w := httptest.NewRecorder()
		route(w, httptest.NewRequest("GET", path, nil))
		fmt.Printf("%-19s %d %s\n", path, w.Code, w.Body)
	}
}
