package main

import (
	"fmt"
	"html/template"
	"os"
)

type gallery struct {
	Title  string
	Photos []string
}

const page = `<h1>{{.Title}}</h1>
{{if .Photos -}}
<p>Photos: {{len .Photos}}</p>
<ol>
{{- range .Photos}}
  <li>{{.}}</li>
{{- end}}
</ol>
{{- else -}}
<p>There are no photos yet.</p>
{{- end}}
`

func main() {
	t := template.New("gallery")
	if _, err := t.Parse(page); err != nil {
		fmt.Println(err)
		return
	}
	galleries := []gallery{
		{"A day at the sea", []string{"Boats", "Sand"}},
		{"Birthday", nil},
	}
	for _, g := range galleries {
		if err := t.Execute(os.Stdout, g); err != nil {
			fmt.Println(err)
		}
	}
}
