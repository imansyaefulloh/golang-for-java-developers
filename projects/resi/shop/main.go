// Command shop shows a shop where its parcels are.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/resi/courier"
)

func main() {
	// Ctrl+C or a server that stops us ends the program normally, and not in the middle of something.
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := run(ctx, os.Getenv, os.Stdout); err != nil {
		log.Fatal(err)
	}
}

// run is the whole program. It ends when ctx ends, or with an error.
// It finds its settings with getenv, and writes its address to out.
func run(ctx context.Context, getenv func(string) string, out io.Writer) error {
	var problems []error
	for _, name := range []string{"DATABASE_URL", "COURIER_URL", "COURIER_KEY", "SHOP_PASSWORD", "PRINTER"} {
		if getenv(name) == "" {
			problems = append(problems, fmt.Errorf("%s is not set", name))
		}
	}
	if err := errors.Join(problems...); err != nil {
		return err
	}
	address := getenv("ADDR")
	if address == "" {
		address = "127.0.0.1:4000"
	}

	s, err := openStore(ctx, getenv("DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("prepare the database: %w", err)
	}
	defer s.Close()
	a := &app{
		store:    s,
		courier:  courier.New(getenv("COURIER_URL"), getenv("COURIER_KEY"), http.DefaultClient),
		now:      time.Now,
		password: getenv("SHOP_PASSWORD"),
		print:    printWith(getenv("PRINTER")),
	}

	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	server := &http.Server{Handler: a.routes(), ReadHeaderTimeout: 5 * time.Second}
	ended := make(chan error, 1)
	go func() { ended <- server.Serve(listener) }()
	fmt.Fprintf(out, "The shop is at http://%s\n", listener.Addr())

	select {
	case err := <-ended:
		return err
	case <-ctx.Done():
		// Visitors who are waiting for a page still get it.
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return server.Shutdown(ctx)
	}
}
