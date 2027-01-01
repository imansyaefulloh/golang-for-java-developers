package main

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sync"

	"example.com/resi/courier"
)

// memoryStore is a storage without a database. TestStorage checks that it
// works like the real one.
type memoryStore struct {
	mu        sync.Mutex
	shipments map[string]shipment
	events    map[string][]courier.Event
}

func newMemoryStore() *memoryStore {
	return &memoryStore{shipments: map[string]shipment{}, events: map[string][]courier.Event{}}
}

func (s *memoryStore) Add(_ context.Context, p shipment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, found := s.shipments[p.Number]; found {
		return fmt.Errorf("the parcel %s is already there", p.Number)
	}
	s.shipments[p.Number] = p
	return nil
}

func (s *memoryStore) All(context.Context) ([]shipment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var all []shipment
	for _, p := range s.shipments {
		all = append(all, p)
	}
	slices.SortFunc(all, func(a, b shipment) int {
		return cmp.Or(b.Created.Compare(a.Created), cmp.Compare(a.Number, b.Number))
	})
	return all, nil
}

func (s *memoryStore) Undelivered(ctx context.Context) ([]shipment, error) {
	list, err := s.All(ctx)
	list = slices.DeleteFunc(list, func(p shipment) bool { return p.Status == "delivered" })
	slices.SortFunc(list, func(a, b shipment) int {
		return cmp.Or(a.Created.Compare(b.Created), cmp.Compare(a.Number, b.Number))
	})
	return list, err
}

func (s *memoryStore) Find(_ context.Context, number string) (shipment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, found := s.shipments[number]
	if !found {
		return shipment{}, errUnknown
	}
	return p, nil
}

func (s *memoryStore) Update(_ context.Context, news courier.Parcel) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, found := s.shipments[news.Number]
	if !found {
		return errUnknown
	}
	p.Status = news.Status
	s.shipments[news.Number] = p
	for _, e := range news.Events {
		isSame := func(old courier.Event) bool {
			return old.At.Equal(e.At) && old.Place == e.Place && old.Status == e.Status
		}
		if !slices.ContainsFunc(s.events[news.Number], isSame) {
			s.events[news.Number] = append(s.events[news.Number], e)
		}
	}
	return nil
}

func (s *memoryStore) Events(_ context.Context, number string) ([]courier.Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.SortedStableFunc(slices.Values(s.events[number]), func(a, b courier.Event) int {
		return a.At.Compare(b.At)
	}), nil
}
