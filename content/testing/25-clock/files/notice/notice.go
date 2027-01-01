// Package notice tells customers where their parcels are.
package notice

import (
	"context"
	"fmt"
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
type Service struct {
	tracker Tracker
	sender  Sender
	now     func() time.Time
	told    map[string]string // the last status that a customer knows
}

// New returns a service that asks a tracker, and sends with a sender.
// Usually, now is time.Now.
func New(tracker Tracker, sender Sender, now func() time.Time) *Service {
	return &Service{tracker, sender, now, map[string]string{}}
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
	if s.told[number] == p.Status {
		return nil
	}
	text := fmt.Sprintf("Your parcel %s: %s", number, p.Status)
	if err := s.sender.Send(ctx, phone, text); err != nil {
		return fmt.Errorf("tell the customer of %s: %w", number, err)
	}
	s.told[number] = p.Status
	return nil
}
