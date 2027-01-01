package main

import (
	"context"
	"net/http"
	"time"

	"example.com/resi/courier"
	"example.com/resi/parcel"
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

// courierService takes our parcels, as a *courier.Client does.
type courierService interface {
	Create(ctx context.Context, l parcel.Label) (string, error)
	Track(ctx context.Context, number string) (courier.Parcel, error)
}

// app is everything that the handlers need.
type app struct {
	store    storage
	courier  courierService
	now      func() time.Time
	password string // of the shop
	print    func(ctx context.Context, text string) error
}

// routes says which function answers which request. All of them need the password.
func (a *app) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", a.home)
	mux.HandleFunc("POST /parcels", a.create)
	mux.HandleFunc("GET /parcels/{number}", a.show)
	mux.HandleFunc("POST /parcels/{number}/print", a.printLabel)
	mux.HandleFunc("GET /late", a.late)
	return requirePassword(a.password, mux)
}
