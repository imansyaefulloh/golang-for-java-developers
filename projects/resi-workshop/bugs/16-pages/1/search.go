// Package search has a page that finds parcels by the name of a customer.
package search

import (
	"html/template"
	"net/http"
	"strings"
	"unicode/utf8"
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
		if utf8.RuneCountInString(name) > 50 {
			http.Error(w, "The name is too long", http.StatusBadRequest)
			return
		}
		data := map[string]any{"Name": name, "Raw": template.HTML(name)}
		if name != "" {
			data["Parcels"] = find(name)
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		page.Execute(w, data)
	})
}

var page = template.Must(template.New("").Parse(`<!doctype html>
<title>Search</title>
<form><input name="q" value="{{.Name}}"><button>Search</button></form>
{{if .Name}}<h2>{{.Raw}}</h2>
<ul>
{{range .Parcels}}<li>{{.}}</li>
{{else}}<li>No parcels</li>
{{end}}</ul>
{{end}}`))
