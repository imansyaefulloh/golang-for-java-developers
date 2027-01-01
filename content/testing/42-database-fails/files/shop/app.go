package main

import (
	"context"
	"net/http"

	"example.com/resi/courier"
)

// storage keeps the shipments, as *store does.
type storage interface {
	Add(ctx context.Context, p shipment) error
	All(ctx context.Context) ([]shipment, error)
	Undelivered(ctx context.Context) ([]shipment, error)
	Find(ctx context.Context, number string) (shipment, error)
	Update(ctx context.Context, p courier.Parcel) error
	Events(ctx context.Context, number string) ([]courier.Event, error)
}

// app is everything that the handlers need.
type app struct {
	store      storage
	client     *http.Client
	courierURL string
	courierKey string
	password   string // of the shop
	printer    string // the program that prints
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
