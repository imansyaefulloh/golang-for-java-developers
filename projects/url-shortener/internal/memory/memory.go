// Package memory keeps links in memory. They are gone when the app stops.
package memory

import (
	"context"
	"sync"
	"time"

	"example.com/url-shortener/internal/link"
)

type Store struct {
	mu    sync.Mutex
	links map[string]link.Link
}

func New() *Store {
	return &Store{links: map[string]link.Link{}}
}

func (s *Store) Add(_ context.Context, code, url string) (link.Link, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, taken := s.links[code]; taken {
		return link.Link{}, link.ErrCodeTaken
	}
	l := link.Link{Code: code, URL: url, CreatedAt: time.Now()}
	s.links[code] = l
	return l, nil
}

func (s *Store) Get(_ context.Context, code string) (link.Link, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.links[code]
	if !ok {
		return link.Link{}, link.ErrNotFound
	}
	return l, nil
}

func (s *Store) Visit(_ context.Context, code string) (link.Link, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.links[code]
	if !ok {
		return link.Link{}, link.ErrNotFound
	}
	l.Visits++
	s.links[code] = l // The map holds copies, so the changed one goes back.
	return l, nil
}

func (s *Store) Ping(context.Context) error { return nil }
