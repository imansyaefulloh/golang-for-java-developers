package main

import (
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
)

// showRequest answers with what the browser sent.
func showRequest(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Method:", r.Method)
	fmt.Fprintln(w, "Host:", r.Host)
	fmt.Fprintln(w, "Path:", r.URL.Path)
	fmt.Fprintln(w, "Color:", r.URL.Query().Get("color"))
	fmt.Fprintln(w)
	for _, name := range slices.Sorted(maps.Keys(r.Header)) {
		fmt.Fprintf(w, "%s: %s\n", name, strings.Join(r.Header[name], ", "))
	}
}
