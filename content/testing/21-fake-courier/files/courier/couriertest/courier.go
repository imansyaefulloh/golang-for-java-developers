// Package couriertest has a courier for tests. It works like the real one,
// but lives in memory.
package couriertest

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"example.com/resi/courier"
	"example.com/resi/parcel"
)

// Courier remembers the parcels that it gets. Create one with New.
type Courier struct {
	mu      sync.Mutex
	parcels map[string]courier.Parcel
}

// New returns a courier without parcels.
func New() *Courier {
	return &Courier{parcels: map[string]courier.Parcel{}}
}

// Create announces a parcel, like the method of courier.Client.
func (c *Courier) Create(_ context.Context, l parcel.Label) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	number := newNumber(len(c.parcels))
	c.parcels[number] = courier.Parcel{Number: number}
	c.add(number, city(l.From), "announced")
	return number, nil
}

// Track returns a parcel, like the method of courier.Client.
func (c *Courier) Track(_ context.Context, number string) (courier.Parcel, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, found := c.parcels[number]
	if !found {
		return courier.Parcel{}, courier.ErrNotFound
	}
	p.Events = slices.Clone(p.Events) // The caller may change its answer, but not our parcel.
	return p, nil
}

// Move lets something happen to a parcel. It panics if there is no such parcel,
// because then the test is wrong.
func (c *Courier) Move(number, place, status string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, found := c.parcels[number]; !found {
		panic("couriertest: there is no parcel " + number)
	}
	c.add(number, place, status)
}

func (c *Courier) add(number, place, status string) {
	p := c.parcels[number]
	p.Status = status
	p.Events = append(p.Events, courier.Event{At: time.Now(), Place: place, Status: status})
	c.parcels[number] = p
}

func city(a parcel.Address) string {
	if len(a.Lines) == 0 {
		return ""
	}
	return a.Lines[len(a.Lines)-1]
}

// newNumber returns a valid tracking number. Of ten check digits, one is right.
func newNumber(n int) string {
	for digit := range 10 {
		if number, err := parcel.Parse(fmt.Sprintf("RSI%08d%d", n, digit)); err == nil {
			return number
		}
	}
	panic("couriertest: too many parcels")
}
