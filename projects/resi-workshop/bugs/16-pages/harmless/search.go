// Package search has a page that finds parcels by the name of a customer.
package search

import (
	"fmt"
	"html"
	"net/http"
	"strings"
)

// Page shows a form, and the parcels that find returns for a name.
//
//   - The name comes from the field q, without spaces around it. If it is empty,
//     the page shows only the form, and doesn't call find.
//   - The form keeps the name. If find returns nothing, the page says "No parcels".
//   - A name has at most 50 characters. For a longer one, the status is 400, and
//     find isn't called.
//   - Names and parcels can contain any text. The page shows it as text.
func Page(find func(name string) []string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimSpace(r.FormValue("q"))
		if len([]rune(name)) > 50 {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, "Please use a shorter name")
			return
		}
		fmt.Fprintf(w, "<!doctype html><h1>Find a parcel</h1><form><input value=\"%s\" name=\"q\"></form>", html.EscapeString(name))
		if name == "" {
			return
		}
		parcels := find(name)
		if len(parcels) == 0 {
			fmt.Fprint(w, "<p>No parcels</p>")
		}
		for _, p := range parcels {
			fmt.Fprintf(w, "<p>%s</p>", html.EscapeString(p))
		}
	})
}
