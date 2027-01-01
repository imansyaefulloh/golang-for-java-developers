package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"maps"
	"net/http"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"example.com/resi/courier"
	"example.com/resi/parcel"
)

// sender is our shop.
var sender = parcel.Address{Name: "Toko Melati", Lines: []string{"Jalan Merdeka 10", "Bandung"}}

// home shows all parcels, and a form for a new one.
func (a *app) home(w http.ResponseWriter, r *http.Request) {
	a.writeHome(w, r, http.StatusOK, "")
}

// writeHome shows the form again as it was sent, with a problem if there is one.
func (a *app) writeHome(w http.ResponseWriter, r *http.Request, status int, problem string) {
	shipments, err := a.store.All(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	writePage(w, status, "home.html", map[string]any{"Shipments": shipments, "Form": r.PostForm, "Problem": problem})
}

// create announces a parcel at the courier, and saves it.
func (a *app) create(w http.ResponseWriter, r *http.Request) {
	to, err := parcel.ReadAddress(r.FormValue("name") + "\n" + r.FormValue("address"))
	if err != nil {
		a.writeHome(w, r, http.StatusBadRequest, "A name and an address are needed")
		return
	}
	grams, err := strconv.Atoi(r.FormValue("grams"))
	if err != nil {
		a.writeHome(w, r, http.StatusBadRequest, "The weight must be a number")
		return
	}
	label := parcel.Label{From: sender, To: to, Grams: grams, Express: r.FormValue("express") != ""}

	// If the visitor leaves now, the courier may already have the parcel. So we finish.
	ctx := context.WithoutCancel(r.Context())
	number, err := a.courier.Create(ctx, label)
	if invalid, ok := errors.AsType[*courier.InvalidError](err); ok {
		a.writeHome(w, r, http.StatusBadRequest, "The courier refuses the parcel: "+describe(invalid.Fields))
		return
	}
	if err != nil {
		log.Println(err)
		http.Error(w, "The courier doesn't take parcels now. Please try again later.", http.StatusBadGateway)
		return
	}
	err = a.store.Add(ctx, shipment{
		Number: number, To: to, Grams: grams, Express: label.Express, Status: "announced", Created: time.Now(),
	})
	if err != nil {
		log.Printf("save the parcel %s: %v", number, err)
		http.Error(w, "The courier has the parcel "+number+", but we couldn't save it. Please write its number down.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// describe returns the problems of fields in one line, always in the same order.
func describe(fields map[string]string) string {
	var all []string
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		all = append(all, name+" "+fields[name])
	}
	return strings.Join(all, ", ")
}

// show asks the courier for news about a parcel, and shows its way.
func (a *app) show(w http.ResponseWriter, r *http.Request) {
	p, err := a.store.Find(r.Context(), r.PathValue("number"))
	if errors.Is(err, errUnknown) {
		http.Error(w, "There is no such parcel", http.StatusNotFound)
		return
	}
	if err != nil {
		fail(w, err)
		return
	}

	if err := a.refresh(r.Context(), p.Number); err != nil {
		log.Println(err) // We still know the old events.
	}
	events, err := a.store.Events(r.Context(), p.Number)
	if err != nil {
		fail(w, err)
		return
	}
	writePage(w, http.StatusOK, "parcel.html", map[string]any{"Shipment": p, "Events": events})
}

// refresh saves the courier's news about a parcel. The visitor waits for it, so it has only five seconds.
func (a *app) refresh(ctx context.Context, number string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	news, err := a.courier.Track(ctx, number)
	if err != nil {
		return fmt.Errorf("track %s: %w", number, err)
	}
	return a.store.Update(ctx, news)
}

// late shows the parcels that should have arrived. A normal parcel arrives
// on the third day after it was sent, and an express parcel on the next day.
func (a *app) late(w http.ResponseWriter, r *http.Request) {
	shipments, err := a.store.Undelivered(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	today := time.Now().Truncate(24 * time.Hour)
	var late []shipment
	for _, p := range shipments {
		days := 3
		if p.Express {
			days = 1
		}
		if today.After(p.Created.Truncate(24*time.Hour).AddDate(0, 0, days)) {
			late = append(late, p)
		}
	}
	writePage(w, http.StatusOK, "late.html", late)
}

// printLabel sends a label to the program that prints.
func (a *app) printLabel(w http.ResponseWriter, r *http.Request) {
	p, err := a.store.Find(r.Context(), r.PathValue("number"))
	if errors.Is(err, errUnknown) {
		http.Error(w, "There is no such parcel", http.StatusNotFound)
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	label := parcel.Label{
		Number:  p.Number,
		From:    sender,
		To:      p.To,
		Grams:   p.Grams,
		Express: p.Express,
	}

	cmd := exec.Command(a.printer)
	cmd.Stdin = strings.NewReader(label.Text())
	cmd.Run()
	writePage(w, http.StatusOK, "printed.html", p)
}
