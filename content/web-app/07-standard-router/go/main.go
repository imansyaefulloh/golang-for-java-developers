package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func text(s string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, s)
	}
}

func gallery(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Gallery "+r.PathValue("id"))
}

func main() {
	mux := http.NewServeMux()
	mux.Handle("GET /{$}", text("Pigura"))
	mux.Handle("GET /contact", text("Write to us"))
	mux.HandleFunc("GET /galleries/{id}", gallery)
	mux.Handle("GET /galleries/new", text("New one"))

	for _, request := range [][2]string{
		{"GET", "/"},
		{"GET", "/contact"},
		{"POST", "/contact"},
		{"GET", "/galleries/7"},
		{"GET", "/galleries/new"},
		{"GET", "/galleries/7/photos"},
	} {
		method, path := request[0], request[1]
		w := httptest.NewRecorder()
		r := httptest.NewRequest(method, path, nil)
		mux.ServeHTTP(w, r)
		fmt.Print(method, " ", path, ": ", w.Code)
		if w.Code == http.StatusOK {
			fmt.Print(" ", w.Body)
		}
		fmt.Println()
	}
}
