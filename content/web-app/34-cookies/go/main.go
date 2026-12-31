package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func home(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("user")
	if err != nil {
		fmt.Println("server: I don't know you")
		http.SetCookie(w, &http.Cookie{
			Name: "user", Value: "dewi", MaxAge: 60,
		})
		return
	}
	fmt.Println("server: hello,", cookie.Value)
}

func main() {
	fmt.Println("first request")
	r := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	home(w, r)
	header := w.Header().Get("Set-Cookie")
	fmt.Println("Set-Cookie:", header)

	cookie, err := http.ParseSetCookie(header)
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, value := range []string{cookie.Value, "budi"} {
		fmt.Println("next request")
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Cookie", cookie.Name+"="+value)
		fmt.Println("Cookie:", r.Header.Get("Cookie"))
		home(httptest.NewRecorder(), r)
	}
}
