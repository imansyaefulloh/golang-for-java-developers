// Command shop shows a shop where its parcels are.
package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"time"

	"example.com/resi/parcel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql
var schema string

var db *pgxpool.Pool

var client = &http.Client{Timeout: 10 * time.Second}

func main() {
	var err error
	db, err = pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	if _, err := db.Exec(context.Background(), schema); err != nil {
		log.Fatal(err)
	}
	address := os.Getenv("ADDR")
	if address == "" {
		address = "127.0.0.1:4000"
	}
	server := &http.Server{Addr: address, Handler: routes()}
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
func routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", home)
	mux.HandleFunc("POST /parcels", create)
	mux.HandleFunc("GET /parcels/{number}", show)
	mux.HandleFunc("POST /parcels/{number}/print", printLabel)
	mux.HandleFunc("GET /late", late)
	return mux
}

// allowed checks the password of the shop.
func allowed(w http.ResponseWriter, r *http.Request) bool {
	_, password, _ := r.BasicAuth()
	if password != os.Getenv("SHOP_PASSWORD") {
		w.Header().Set("WWW-Authenticate", `Basic realm="shop"`)
		http.Error(w, "The password is wrong", http.StatusUnauthorized)
		return false
	}
	return true
}

func head(w http.ResponseWriter, title string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, "<!doctype html>\n<html lang=\"en\">\n<title>%s</title>\n<h1>%s</h1>\n", title, title)
}

// home shows all parcels, and a form for a new one.
func home(w http.ResponseWriter, r *http.Request) {
	if !allowed(w, r) {
		return
	}
	rows, err := db.Query(r.Context(), "SELECT number, name, status, created_at FROM parcels ORDER BY created_at DESC, number")
	if err != nil {
		log.Println(err)
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	head(w, "Our parcels")
	fmt.Fprint(w, "<table>\n<tr><th>Number</th><th>For</th><th>Status</th><th>Since</th></tr>\n")
	for rows.Next() {
		var number, name, status string
		var created time.Time
		if err := rows.Scan(&number, &name, &status, &created); err != nil {
			log.Println(err)
			return
		}
		fmt.Fprintf(w, "<tr><td><a href=\"/parcels/%s\">%s</a></td><td>%s</td><td>%s</td><td>%s</td></tr>\n",
			number, number, name, status, created.Format("2 Jan 2006"))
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
func create(w http.ResponseWriter, r *http.Request) {
	if !allowed(w, r) {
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
	req, err := http.NewRequest("POST", os.Getenv("COURIER_URL")+"/v1/parcels", bytes.NewReader(body))
	if err != nil {
		log.Println(err)
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	req.Header.Set("Authorization", "Bearer "+os.Getenv("COURIER_KEY"))
	resp, err := client.Do(req)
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
	db.Exec(r.Context(), "INSERT INTO parcels (number, name, address, grams, express, status, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7)",
		created.Number, to.Name, strings.Join(to.Lines, "\n"), grams, express, "announced", time.Now())
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// show asks the courier for news about a parcel, and shows its way.
func show(w http.ResponseWriter, r *http.Request) {
	if !allowed(w, r) {
		return
	}
	number := r.PathValue("number")
	var name, address string
	err := db.QueryRow(r.Context(), "SELECT name, address FROM parcels WHERE number = $1", number).Scan(&name, &address)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "There is no such parcel", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Println(err)
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}

	req, err := http.NewRequest("GET", os.Getenv("COURIER_URL")+"/v1/parcels/"+number, nil)
	if err != nil {
		log.Println(err)
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	req.Header.Set("Authorization", "Bearer "+os.Getenv("COURIER_KEY"))
	resp, err := client.Do(req)
	if err != nil {
		log.Println(err) // We still know the old events.
	} else {
		defer resp.Body.Close()
		var p struct {
			Status string
			Events []struct {
				At            time.Time
				Place, Status string
			}
		}
		if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
			log.Println(err)
		} else if resp.StatusCode == 200 {
			for _, e := range p.Events {
				if _, err := db.Exec(r.Context(), "INSERT INTO events (number, at, place, status) VALUES ($1, $2, $3, $4)", number, e.At, e.Place, e.Status); err != nil {
					log.Println(err)
				}
			}
			if _, err := db.Exec(r.Context(), "UPDATE parcels SET status = $1 WHERE number = $2", p.Status, number); err != nil {
				log.Println(err)
			}
		}
	}

	rows, err := db.Query(r.Context(), "SELECT at, place, status FROM events WHERE number = $1 ORDER BY at", number)
	if err != nil {
		log.Println(err)
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	head(w, "Parcel "+number)
	fmt.Fprintf(w, "<p>For %s, %s</p>\n<ol>\n", name, strings.ReplaceAll(address, "\n", ", "))
	for rows.Next() {
		var at time.Time
		var place, status string
		if err := rows.Scan(&at, &place, &status); err != nil {
			log.Println(err)
			return
		}
		fmt.Fprintf(w, "<li>%s: %s, %s</li>\n", at.Format("2 Jan 2006 15:04"), place, status)
	}
	fmt.Fprintf(w, `</ol>
<form method="post" action="/parcels/%s/print"><button>Print the label</button></form>
<p><a href="/">All parcels</a></p>
`, number)
}

// late shows the parcels that should have arrived. A normal parcel arrives
// on the third day after it was sent, and an express parcel on the next day.
func late(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(r.Context(), "SELECT number, name, express, created_at FROM parcels WHERE status <> 'delivered' ORDER BY created_at, number")
	if err != nil {
		log.Println(err)
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	today := time.Now().Truncate(24 * time.Hour)
	head(w, "Late parcels")
	fmt.Fprint(w, "<ul>\n")
	for rows.Next() {
		var number, name string
		var express bool
		var created time.Time
		if err := rows.Scan(&number, &name, &express, &created); err != nil {
			log.Println(err)
			return
		}
		days := 3
		if express {
			days = 1
		}
		if today.After(created.Truncate(24*time.Hour).AddDate(0, 0, days)) {
			fmt.Fprintf(w, "<li><a href=\"/parcels/%s\">%s</a> for %s</li>\n", number, number, name)
		}
	}
	fmt.Fprint(w, "</ul>\n<p><a href=\"/\">All parcels</a></p>\n")
}

// printLabel sends a label to the program that prints.
func printLabel(w http.ResponseWriter, r *http.Request) {
	if !allowed(w, r) {
		return
	}
	number := r.PathValue("number")
	label := parcel.Label{
		Number: number,
		From:   parcel.Address{Name: "Toko Melati", Lines: []string{"Jalan Merdeka 10", "Bandung"}},
	}
	var address string
	err := db.QueryRow(r.Context(), "SELECT name, address, grams, express FROM parcels WHERE number = $1", number).
		Scan(&label.To.Name, &address, &label.Grams, &label.Express)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "There is no such parcel", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Println(err)
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	label.To.Lines = strings.Split(address, "\n")

	cmd := exec.Command(os.Getenv("PRINTER"))
	cmd.Stdin = strings.NewReader(label.Text())
	cmd.Run()
	head(w, "Printed")
	fmt.Fprintf(w, "<p>The label for %s is printed.</p>\n<p><a href=\"/\">All parcels</a></p>\n", number)
}
