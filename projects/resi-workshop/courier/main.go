// Command courier is the computer of a made-up courier, for the course
// "Test a Go program". It keeps its parcels in memory, and forgets them at the end.
package main

import (
	"cmp"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	address := flag.String("addr", "127.0.0.1:4010", "where the courier listens")
	delay := flag.Duration("delay", 0, "how long each answer takes, such as 300ms")
	busy := flag.Bool("busy", false, "refuse every other request with 429")
	flag.Parse()

	// A key for practice, and not a secret.
	key := cmp.Or(os.Getenv("COURIER_KEY"), "only-for-practice")
	c := newCourier(key, time.Now)
	c.delay, c.busy = *delay, *busy

	fmt.Printf("The courier is at http://%s, and the key is %s\n", *address, key)
	server := &http.Server{Addr: *address, Handler: c, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
