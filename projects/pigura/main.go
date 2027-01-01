package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/pigura/internal/download"
	"example.com/pigura/internal/handlers"
	"example.com/pigura/internal/models"
	"example.com/pigura/internal/photos"
	"example.com/pigura/static"
)

func main() {
	s, err := readSettings(os.Getenv)
	if err != nil {
		log.Fatalf("wrong settings:\n%v", err)
	}
	listener, err := net.Listen("tcp", s.Address)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	context.AfterFunc(ctx, stop) // A second signal ends the program at once.
	if err := run(ctx, s, listener); err != nil {
		log.Fatal(err)
	}
}

// run answers requests until the context ends. Then it finishes what it has begun.
func run(ctx context.Context, s settings, listener net.Listener) error {
	db, err := models.Open(ctx, s.Database)
	if err != nil {
		return err
	}
	defer db.Close()
	app := handlers.App{
		DB:            db,
		Users:         models.Users{DB: db},
		Sessions:      models.Sessions{DB: db},
		Resets:        models.Resets{DB: db},
		Galleries:     models.Galleries{DB: db},
		Photos:        photos.Store{Dir: s.PhotosDir},
		Downloads:     download.New(download.Public),
		Connections:   models.Connections{DB: db},
		OAuth:         s.OAuth,
		Mailer:        s.Mail,
		Jobs:          &handlers.Jobs{},
		BaseURL:       s.BaseURL,
		SecureCookies: s.secure(),
	}
	server := newServer(app.Routes())
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	if _, ok := static.Files["app.css"]; !ok {
		log.Print("static/files/app.css is missing, so the pages have no styles")
	}
	log.Printf("Pigura runs at %s", s.BaseURL)
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	log.Print("Pigura stops")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err = server.Shutdown(ctx)
	app.Jobs.Wait()
	return err
}

// newServer returns a server that doesn't wait forever for slow clients.
func newServer(handler http.Handler) *http.Server {
	return &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second, // for the whole request; uploads get more
		IdleTimeout:       2 * time.Minute,
	}
}
