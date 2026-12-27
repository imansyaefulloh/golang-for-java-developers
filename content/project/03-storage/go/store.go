package main

import (
	"errors"
	"sync"
)

type Link struct {
	Code, URL string
	Visits    int64
}

var (
	ErrNotFound  = errors.New("link not found")
	ErrCodeTaken = errors.New("code is already taken")
)

type Store interface {
	Add(code, url string) error
	Visit(code string) (Link, error)
}

// MemoryStore is a Store, because it has the right methods.
type MemoryStore struct {
	mu    sync.Mutex
	links map[string]Link
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{links: map[string]Link{}}
}

func (s *MemoryStore) Add(code, url string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, taken := s.links[code]; taken {
		return ErrCodeTaken
	}
	s.links[code] = Link{Code: code, URL: url}
	return nil
}

func (s *MemoryStore) Visit(code string) (Link, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.links[code]
	if !ok {
		return Link{}, ErrNotFound
	}
	l.Visits++
	s.links[code] = l // The map holds copies.
	return l, nil
}
