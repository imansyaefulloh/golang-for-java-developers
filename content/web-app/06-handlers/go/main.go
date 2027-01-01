package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

// page is a handler, because it has the method ServeHTTP.
type page struct{ text string }

func (p page) ServeHTTP(
	w http.ResponseWriter, r *http.Request,
) {
	fmt.Fprint(w, p.text)
}

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hello from "+r.URL.Path)
}

// logged wraps a handler in another one.
func logged(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			fmt.Println("log:", r.Method, r.URL.Path)
			next.ServeHTTP(w, r)
		})
}

func show(h http.Handler) {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/test", nil))
	fmt.Println(w.Body)
}

func main() {
	show(page{"Write to us"})
	show(http.HandlerFunc(hello))
	show(logged(page{"Write to us"}))
}
