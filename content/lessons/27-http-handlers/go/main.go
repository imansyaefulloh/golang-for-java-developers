package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
)

var stock = map[string]int{"tea": 12, "rice": 3}

// showStock answers with the number of pieces in stock.
func showStock(w http.ResponseWriter, r *http.Request) {
	product := r.PathValue("product")
	count, ok := stock[product]
	if !ok {
		http.Error(w, "no such product", http.StatusNotFound)
		return
	}
	fmt.Fprintf(w, "%d in stock\n", count)
}

// get asks the server, and prints its answer.
func get(url string) {
	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("%d: %s", resp.StatusCode, body)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /stock/{product}", showStock)

	server := httptest.NewServer(mux) // on any free port
	defer server.Close()

	get(server.URL + "/stock/tea")
	get(server.URL + "/stock/coffee")
}
