package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// A real key is random, and isn't in the code.
var key = []byte("only the server knows this")

func signature(value string) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(value))
	return hex.EncodeToString(mac.Sum(nil)[:8])
}

func sign(value string) string {
	return value + "." + signature(value)
}

func check(signed string) (value string, ok bool) {
	i := strings.LastIndex(signed, ".")
	if i < 0 {
		return "", false
	}
	value = signed[:i]
	want := []byte(signature(value))
	return value, hmac.Equal([]byte(signed[i+1:]), want)
}

func main() {
	cookie := sign("dewi")
	changed := strings.Replace(cookie, "dewi", "budi", 1)
	for _, c := range []string{cookie, changed, "budi"} {
		_, ok := check(c)
		fmt.Printf("%-22s %t\n", c, ok)
	}
}
