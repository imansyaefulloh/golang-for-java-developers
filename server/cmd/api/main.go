// Command api takes visitors' programs and passes them to the runners.
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/queue"
	"github.com/imansyaefulloh/golang-for-java-developers/server/internal/web"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "health" {
		// The image has no shell or curl, so the program checks itself.
		if err := checkHealth("http://127.0.0.1:8080"); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		slog.Error("the api stops", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	secret := os.Getenv("RUNNER_SECRET")
	if secret == "" {
		return errors.New("RUNNER_SECRET is missing")
	}
	visitors, err := net.Listen("tcp", cmp.Or(os.Getenv("API_ADDRESS"), ":8080"))
	if err != nil {
		return err
	}
	runners, err := net.Listen("tcp", cmp.Or(os.Getenv("API_RUNNERS_ADDRESS"), ":9000"))
	if err != nil {
		visitors.Close()
		return err
	}
	return serve(ctx, visitors, runners, secret, slog.Default())
}

// serve answers visitors and runners on separate addresses until the context
// ends. Only the internal network can reach the runners' one.
func serve(ctx context.Context, visitors, runners net.Listener, secret string, log *slog.Logger) error {
	jobs := queue.New(secret)
	// Ending this context ends the requests that are still open.
	open, end := context.WithCancel(context.WithoutCancel(ctx))
	defer end()
	server := func(handler http.Handler) *http.Server {
		return &http.Server{
			Handler:           handler,
			ReadHeaderTimeout: 5 * time.Second,
			IdleTimeout:       time.Minute,
			BaseContext:       func(net.Listener) context.Context { return open },
			ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelWarn),
		}
	}
	site, desk := server(web.Handler(jobs, log)), server(jobs.Runners())

	failed := make(chan error, 2)
	go func() { failed <- site.Serve(visitors) }()
	go func() { failed <- desk.Serve(runners) }()
	log.Info("ready", "visitors", visitors.Addr().String(), "runners", runners.Addr().String())

	var err error
	select {
	case err = <-failed:
	case <-ctx.Done():
	}
	end()
	last, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for _, one := range []*http.Server{site, desk} {
		if one.Shutdown(last) != nil {
			one.Close()
		}
	}
	return err
}

func checkHealth(address string) error {
	client := &http.Client{Timeout: 3 * time.Second}
	response, err := client.Get(address + "/api/health")
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("the api answered %s", response.Status)
	}
	return nil
}
