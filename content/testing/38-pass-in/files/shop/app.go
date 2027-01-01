// Command shop shows a shop where its parcels are.
package main

import (
	"context"
	_ "embed"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql
var schema string

// app is everything that the handlers need.
type app struct {
	db         *pgxpool.Pool
	client     *http.Client
	courierURL string
	courierKey string
	password   string // of the shop
	printer    string // the program that prints
}

func main() {
	db, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	if _, err := db.Exec(context.Background(), schema); err != nil {
		log.Fatal(err)
	}
	a := &app{
		db:         db,
		client:     &http.Client{Timeout: 10 * time.Second},
		courierURL: os.Getenv("COURIER_URL"),
		courierKey: os.Getenv("COURIER_KEY"),
		password:   os.Getenv("SHOP_PASSWORD"),
		printer:    os.Getenv("PRINTER"),
	}
	address := os.Getenv("ADDR")
	if address == "" {
		address = "127.0.0.1:4000"
	}
	server := &http.Server{Addr: address, Handler: a.routes()}
	go func() {
		log.Println("The shop is at http://" + address)
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	// Ctrl+C ends the program normally, and not in the middle of something.
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	<-ctx.Done()
	if err := server.Shutdown(context.Background()); err != nil {
		log.Fatal(err)
	}
}

// routes says which function answers which request.
func (a *app) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", a.home)
	mux.HandleFunc("POST /parcels", a.create)
	mux.HandleFunc("GET /parcels/{number}", a.show)
	mux.HandleFunc("POST /parcels/{number}/print", a.printLabel)
	mux.HandleFunc("GET /late", a.late)
	return mux
}

// allowed checks the password of the shop.
func (a *app) allowed(w http.ResponseWriter, r *http.Request) bool {
	_, password, _ := r.BasicAuth()
	if password != a.password {
		w.Header().Set("WWW-Authenticate", `Basic realm="shop"`)
		http.Error(w, "The password is wrong", http.StatusUnauthorized)
		return false
	}
	return true
}
