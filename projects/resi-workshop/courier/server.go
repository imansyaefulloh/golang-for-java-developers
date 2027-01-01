package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"math/big"
	"net/http"
	"sync"
	"time"
)

type parcel struct {
	Number string  `json:"number"`
	Status string  `json:"status"`
	Events []event `json:"events"`
}

type event struct {
	At     time.Time `json:"at"`
	Place  string    `json:"place"`
	Status string    `json:"status"`
}

type address struct {
	Name  string   `json:"name"`
	Lines []string `json:"lines"`
}

type order struct {
	From    address `json:"from"`
	To      address `json:"to"`
	Grams   int     `json:"grams"`
	Express bool    `json:"express"`
}

type courier struct {
	key   string
	now   func() time.Time
	delay time.Duration
	busy  bool
	mux   *http.ServeMux

	mu       sync.Mutex
	requests int
	parcels  map[string][]event // also the events that are still to come
}

func newCourier(key string, now func() time.Time) *courier {
	c := &courier{key: key, now: now, mux: http.NewServeMux(), parcels: samples()}
	c.mux.HandleFunc("GET /v1/parcels/{number}", c.track)
	c.mux.HandleFunc("POST /v1/parcels", c.create)
	return c
}

// samples are parcels that never change.
func samples() map[string][]event {
	at := func(day, hour int) time.Time { return time.Date(2026, time.November, day, hour, 0, 0, 0, time.UTC) }
	return map[string][]event{
		"RSI123456782": {
			{at(2, 3), "Bandung", "announced"},
			{at(2, 9), "Bandung", "on the way"},
			{at(4, 2), "Yogyakarta", "delivered"},
		},
		"RSI409173267": {
			{at(3, 1), "Bandung", "announced"},
			{at(3, 8), "Bandung", "on the way"},
		},
	}
}

func (c *courier) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL.Path)
	select {
	case <-time.After(c.delay):
	case <-r.Context().Done():
		return
	}
	if r.Header.Get("Authorization") != "Bearer "+c.key {
		answer(w, http.StatusUnauthorized, map[string]string{"error": "a valid key is needed"})
		return
	}
	// As at many services, everyone who knows this could act as the shop.
	http.SetCookie(w, &http.Cookie{Name: "session", Value: rand.Text(), HttpOnly: true})
	if c.refuse() {
		w.Header().Set("Retry-After", "1")
		answer(w, http.StatusTooManyRequests, map[string]string{"error": "too many requests"})
		return
	}
	c.mux.ServeHTTP(w, r)
}

func (c *courier) refuse() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.requests++
	return c.busy && c.requests%2 == 1
}

func (c *courier) track(w http.ResponseWriter, r *http.Request) {
	number := r.PathValue("number")
	c.mu.Lock()
	all, found := c.parcels[number]
	c.mu.Unlock()
	if !found {
		answer(w, http.StatusNotFound, map[string]string{"error": "there is no such parcel"})
		return
	}
	p := parcel{Number: number}
	for _, e := range all {
		if !e.At.After(c.now()) {
			p.Events = append(p.Events, e)
			p.Status = e.Status
		}
	}
	answer(w, http.StatusOK, p)
}

func (c *courier) create(w http.ResponseWriter, r *http.Request) {
	var o order
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&o); err != nil {
		answer(w, http.StatusBadRequest, map[string]string{"error": "the parcel must be JSON"})
		return
	}
	if fields := o.problems(); len(fields) > 0 {
		answer(w, http.StatusUnprocessableEntity, map[string]any{"error": "wrong fields", "fields": fields})
		return
	}
	city := func(a address) string { return a.Lines[len(a.Lines)-1] }
	start := c.now().UTC().Truncate(time.Second)
	c.mu.Lock()
	defer c.mu.Unlock()
	number := c.newNumber()
	// This courier is very fast, so that nobody has to wait for days.
	c.parcels[number] = []event{
		{start, city(o.From), "announced"},
		{start.Add(time.Minute), city(o.From), "on the way"},
		{start.Add(3 * time.Minute), city(o.To), "delivered"},
	}
	answer(w, http.StatusCreated, map[string]string{"number": number})
}

func (o order) problems() map[string]string {
	fields := map[string]string{}
	maps.Copy(fields, o.From.problems("from"))
	maps.Copy(fields, o.To.problems("to"))
	if o.Grams < 1 || o.Grams > 30_000 {
		fields["grams"] = "must be between 1 and 30000"
	}
	return fields
}

func (a address) problems(field string) map[string]string {
	if a.Name == "" || len(a.Lines) == 0 {
		return map[string]string{field: "needs a name and a line"}
	}
	return nil
}

// newNumber returns a number that isn't used yet.
func (c *courier) newNumber() string {
	for {
		n, err := rand.Int(rand.Reader, big.NewInt(100_000_000))
		if err != nil {
			panic(err)
		}
		digits := fmt.Sprintf("%08d", n)
		number := "RSI" + digits + checkDigit(digits)
		if _, used := c.parcels[number]; !used {
			return number
		}
	}
}

// checkDigit follows the Luhn algorithm.
func checkDigit(digits string) string {
	sum := 0
	for i := range len(digits) {
		digit := int(digits[len(digits)-1-i] - '0')
		if i%2 == 0 {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
	}
	return fmt.Sprint((10 - sum%10) % 10)
}

func answer(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Println(err)
	}
}
