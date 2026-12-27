// The URL shortener: a small API that stores links in PostgreSQL.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/url-shortener/internal/postgres"
	"example.com/url-shortener/internal/web"
)

func main() {
	if err := run(); err != nil {
		slog.Error("the app stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	// Ctrl+C and "docker compose stop" cancel this context.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL is not set")
	}
	store, err := postgres.Open(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer store.Close()

	server := &http.Server{
		Handler:           web.NewHandler(store, setting("BASE_URL", "http://localhost:8080")),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       time.Minute,
	}
	listener, err := net.Listen("tcp", setting("ADDR", "localhost:8080"))
	if err != nil {
		return err
	}
	slog.Info("the app is ready", "address", listener.Addr().String())

	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	slog.Info("stopping")
	stop() // From now on, Ctrl+C ends the app at once.
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	return server.Shutdown(ctx) // Takes no new requests, and waits for the running ones.
}

// setting returns an environment variable, or the fallback if it is missing.
func setting(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
