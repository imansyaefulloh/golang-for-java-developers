package main

import (
	"fmt"
	"html/template"
	"os"
)

const page = `<p>{{.}}</p>
<a href="{{.}}">My website</a>
`

func main() {
	t := template.New("profile")
	if _, err := t.Parse(page); err != nil {
		fmt.Println(err)
		return
	}
	texts := []string{
		"https://dewi.example/?a=1&b=2",
		"<script>steal()</script>",
		`"><script>steal()</script>`,
		"javascript:steal()",
	}
	for _, text := range texts {
		fmt.Println("---", text)
		if err := t.Execute(os.Stdout, text); err != nil {
			fmt.Println(err)
		}
	}
}
