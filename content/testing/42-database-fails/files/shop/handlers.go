package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"example.com/resi/courier"
	"example.com/resi/parcel"
)

func head(w http.ResponseWriter, title string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, "<!doctype html>\n<html lang=\"en\">\n<title>%s</title>\n<h1>%s</h1>\n", title, title)
}

// home shows all parcels, and a form for a new one.
func (a *app) home(w http.ResponseWriter, r *http.Request) {
	if !a.allowed(w, r) {
		return
	}
	shipments, err := a.store.All(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	head(w, "Our parcels")
	fmt.Fprint(w, "<table>\n<tr><th>Number</th><th>For</th><th>Status</th><th>Since</th></tr>\n")
	for _, p := range shipments {
		fmt.Fprintf(w, "<tr><td><a href=\"/parcels/%s\">%s</a></td><td>%s</td><td>%s</td><td>%s</td></tr>\n",
			p.Number, p.Number, p.To.Name, p.Status, p.Created.Format("2 Jan 2006"))
	}
	fmt.Fprint(w, `</table>
<p><a href="/late">Late parcels</a></p>
<h2>New parcel</h2>
<form method="post" action="/parcels">
<p><label>Name <input name="name" value=""></label></p>
<p><label>Address <textarea name="address"></textarea></label></p>
<p><label>Grams <input name="grams" value=""></label></p>
<p><label><input type="checkbox" name="express"> Express</label></p>
<p><button>Send</button></p>
</form>
`)
}

// create announces a parcel at the courier, and saves it.
func (a *app) create(w http.ResponseWriter, r *http.Request) {
	if !a.allowed(w, r) {
		return
	}
	to, err := parcel.ReadAddress(r.FormValue("name") + "\n" + r.FormValue("address"))
	if err != nil {
		http.Error(w, "A name and an address are needed", http.StatusBadRequest)
		return
	}
	grams, err := strconv.Atoi(r.FormValue("grams"))
	if err != nil {
		http.Error(w, "The weight must be a number", http.StatusBadRequest)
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
		log.Println(err)
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	req, err := http.NewRequest("POST", a.courierURL+"/v1/parcels", bytes.NewReader(body))
	if err != nil {
		log.Println(err)
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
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
	if !a.allowed(w, r) {
		return
	}
	p, err := a.store.Find(r.Context(), r.PathValue("number"))
	if errors.Is(err, errUnknown) {
		http.Error(w, "There is no such parcel", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Println(err)
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}

	req, err := http.NewRequest("GET", a.courierURL+"/v1/parcels/"+p.Number, nil)
	if err != nil {
		log.Println(err)
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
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
		log.Println(err)
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	head(w, "Parcel "+p.Number)
	fmt.Fprintf(w, "<p>For %s, %s</p>\n<ol>\n", p.To.Name, strings.Join(p.To.Lines, ", "))
	for _, e := range events {
		fmt.Fprintf(w, "<li>%s: %s, %s</li>\n", e.At.Format("2 Jan 2006 15:04"), e.Place, e.Status)
	}
	fmt.Fprintf(w, `</ol>
<form method="post" action="/parcels/%s/print"><button>Print the label</button></form>
<p><a href="/">All parcels</a></p>
`, p.Number)
}

// late shows the parcels that should have arrived. A normal parcel arrives
// on the third day after it was sent, and an express parcel on the next day.
func (a *app) late(w http.ResponseWriter, r *http.Request) {
	shipments, err := a.store.Undelivered(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	today := time.Now().Truncate(24 * time.Hour)
	head(w, "Late parcels")
	fmt.Fprint(w, "<ul>\n")
	for _, p := range shipments {
		days := 3
		if p.Express {
			days = 1
		}
		if today.After(p.Created.Truncate(24*time.Hour).AddDate(0, 0, days)) {
			fmt.Fprintf(w, "<li><a href=\"/parcels/%s\">%s</a> for %s</li>\n", p.Number, p.Number, p.To.Name)
		}
	}
	fmt.Fprint(w, "</ul>\n<p><a href=\"/\">All parcels</a></p>\n")
}

// printLabel sends a label to the program that prints.
func (a *app) printLabel(w http.ResponseWriter, r *http.Request) {
	if !a.allowed(w, r) {
		return
	}
	p, err := a.store.Find(r.Context(), r.PathValue("number"))
	if errors.Is(err, errUnknown) {
		http.Error(w, "There is no such parcel", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Println(err)
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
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
	head(w, "Printed")
	fmt.Fprintf(w, "<p>The label for %s is printed.</p>\n<p><a href=\"/\">All parcels</a></p>\n", p.Number)
}
