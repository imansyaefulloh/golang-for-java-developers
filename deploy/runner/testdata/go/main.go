package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"program/bank"
)

func main() {
	var wait sync.WaitGroup
	var body []byte
	wait.Go(func() {
		body, _ = json.Marshal(map[string]int{"balance": bank.Deposit(40, 2), "status": http.StatusOK})
	})
	wait.Wait()
	fmt.Println("Go works:", string(body), "→ ✓")
}
