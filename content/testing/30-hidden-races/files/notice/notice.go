// Package notice tells customers where their parcels are.
package notice

import (
	"context"
	"fmt"
	"sync"
	"time"

	"example.com/resi/courier"
)

// Tracker knows where parcels are, as a *courier.Client does.
type Tracker interface {
	Track(ctx context.Context, number string) (courier.Parcel, error)
}

// Sender sends a text to a phone.
type Sender interface {
	Send(ctx context.Context, phone, text string) error
}

// Service sends a message when the status of a parcel changes.
// Several goroutines can use it.
type Service struct {
	tracker Tracker
	sender  Sender
	now     func() time.Time

	mu   sync.Mutex
	told map[string]string // the last status that a customer knows, or is about to hear
}

// New returns a service that asks a tracker, and sends with a sender.
// Usually, now is time.Now.
func New(tracker Tracker, sender Sender, now func() time.Time) *Service {
	return &Service{tracker: tracker, sender: sender, now: now, told: map[string]string{}}
}

// Our customers live in the west of Indonesia, seven hours before UTC.
var customerZone = time.FixedZone("WIB", 7*60*60)

// quiet says whether customers sleep at a time.
func quiet(t time.Time) bool {
	hour := t.In(customerZone).Hour()
	return hour >= 21 || hour < 7
}

// Update asks for a parcel, and tells its customer if there is news.
// From 21:00 to 7:00, it does nothing, so the customer hears about it later.
func (s *Service) Update(ctx context.Context, number, phone string) error {
	if quiet(s.now()) {
		return nil
	}
	p, err := s.tracker.Track(ctx, number)
	if err != nil {
		return fmt.Errorf("track %s: %w", number, err)
	}
	before, news := s.claim(number, p.Status)
	if !news {
		return nil
	}
	text := fmt.Sprintf("Your parcel %s: %s", number, p.Status)
	if err := s.sender.Send(ctx, phone, text); err != nil {
		s.giveBack(number, p.Status, before)
		return fmt.Errorf("tell the customer of %s: %w", number, err)
	}
	return nil
}

// claim checks for news and remembers it, both in one step. Only one goroutine
// gets true, and sends the message. It also returns what was told before.
func (s *Service) claim(number, status string) (before string, news bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	before = s.told[number]
	s.told[number] = status
	return before, before != status
}

// giveBack forgets a claim whose message wasn't sent.
func (s *Service) giveBack(number, status, before string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.told[number] == status {
		s.told[number] = before
	}
}
