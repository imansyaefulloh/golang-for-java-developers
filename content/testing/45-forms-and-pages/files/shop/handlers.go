package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"example.com/resi/courier"
	"example.com/resi/parcel"
)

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
	express := r.FormValue("express") != ""

	body, err := json.Marshal(map[string]any{
		"from":    map[string]any{"name": "Toko Melati", "lines": []string{"Jalan Merdeka 10", "Bandung"}},
		"to":      map[string]any{"name": to.Name, "lines": to.Lines},
		"grams":   grams,
		"express": express,
	})
	if err != nil {
		fail(w, err)
		return
	}
	req, err := http.NewRequest("POST", a.courierURL+"/v1/parcels", bytes.NewReader(body))
	if err != nil {
		fail(w, err)
		return
	}
	req.Header.Set("Authorization", "Bearer "+a.courierKey)
	resp, err := a.client.Do(req)
	if err != nil {
		log.Println(err)
		http.Error(w, "The courier doesn't answer", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != 201 {
		http.Error(w, "The courier refused the parcel", http.StatusBadGateway)
		return
	}
	var created struct{ Number string }
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		log.Println(err)
		http.Error(w, "The courier's answer is strange", http.StatusBadGateway)
		return
	}

	// From here on, the parcel exists. So it is saved even if the visitor has left.
	err = a.store.Add(context.WithoutCancel(r.Context()), shipment{
		Number: created.Number, To: to, Grams: grams, Express: express, Status: "announced", Created: time.Now(),
	})
	if err != nil {
		log.Printf("save the parcel %s: %v", created.Number, err)
		http.Error(w, "The courier has the parcel "+created.Number+", but we couldn't save it. Please write its number down.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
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

	req, err := http.NewRequest("GET", a.courierURL+"/v1/parcels/"+p.Number, nil)
	if err != nil {
		fail(w, err)
		return
	}
	req.Header.Set("Authorization", "Bearer "+a.courierKey)
	resp, err := a.client.Do(req)
	if err != nil {
		log.Println(err) // We still know the old events.
	} else {
		defer resp.Body.Close()
		var news courier.Parcel
		if err := json.NewDecoder(resp.Body).Decode(&news); err != nil {
			log.Println(err)
		} else if resp.StatusCode == 200 {
			news.Number = p.Number
			if err := a.store.Update(r.Context(), news); err != nil {
				log.Println(err)
			}
		}
	}

	events, err := a.store.Events(r.Context(), p.Number)
	if err != nil {
		fail(w, err)
		return
	}
	writePage(w, http.StatusOK, "parcel.html", map[string]any{"Shipment": p, "Events": events})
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
		From:    parcel.Address{Name: "Toko Melati", Lines: []string{"Jalan Merdeka 10", "Bandung"}},
		To:      p.To,
		Grams:   p.Grams,
		Express: p.Express,
	}

	cmd := exec.Command(a.printer)
	cmd.Stdin = strings.NewReader(label.Text())
	cmd.Run()
	writePage(w, http.StatusOK, "printed.html", p)
}
