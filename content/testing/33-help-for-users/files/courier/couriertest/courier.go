// Package couriertest has a courier for tests. It works like the real one,
// but lives in memory.
//
// Most tests need only New, and pass the result to their own code. NewClient is
// for code that needs a *courier.Client.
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
	broken  error
}

// New returns a courier without parcels.
func New() *Courier {
	return &Courier{parcels: map[string]courier.Parcel{}}
}

// Create announces a parcel, like the method of courier.Client.
func (c *Courier) Create(_ context.Context, l parcel.Label) (string, error) {
	if fields := problems(l); len(fields) > 0 {
		return "", &courier.InvalidError{Fields: fields}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.broken != nil {
		return "", c.broken
	}
	number := newNumber(len(c.parcels))
	c.parcels[number] = courier.Parcel{Number: number}
	c.add(number, city(l.From), "announced")
	return number, nil
}

// Track returns a parcel, like the method of courier.Client.
func (c *Courier) Track(_ context.Context, number string) (courier.Parcel, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.broken != nil {
		return courier.Parcel{}, c.broken
	}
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

// Break lets every request fail with an error, such as courier.ErrUnavailable.
// After Break(nil), the courier works again.
func (c *Courier) Break(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.broken = err
}

func (c *Courier) add(number, place, status string) {
	p := c.parcels[number]
	p.Status = status
	p.Events = append(p.Events, courier.Event{At: time.Now(), Place: place, Status: status})
	c.parcels[number] = p
}

func city(a parcel.Address) string { return a.Lines[len(a.Lines)-1] }

// problems returns the fields that the real courier refuses.
func problems(l parcel.Label) map[string]string {
	fields := map[string]string{}
	for name, a := range map[string]parcel.Address{"from": l.From, "to": l.To} {
		if a.Name == "" || len(a.Lines) == 0 {
			fields[name] = "needs a name and a line"
		}
	}
	if l.Grams < 1 || l.Grams > 30_000 {
		fields["grams"] = "must be between 1 and 30000"
	}
	return fields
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
