package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
)

func describe(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "can't read", 400)
		return
	}
	fmt.Println(r.Method, r.URL.Path)
	fmt.Println("  query:", r.URL.RawQuery)
	fmt.Println("  agent:", r.Header.Get("user-agent"))
	fmt.Println("  body: ", string(body))
}

func send(method, target, text string) {
	body := strings.NewReader(text)
	r := httptest.NewRequest(method, target, body)
	r.Header.Set("User-Agent", "example")
	describe(httptest.NewRecorder(), r)
}

func main() {
	send("GET", "/galleries?page=2&sort=title", "")
	send("GET", "/questions/caf%C3%A9", "")
	send("POST", "/contact", "name=Rani&text=Hello%21")
}
