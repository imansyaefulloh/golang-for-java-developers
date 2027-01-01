package models

import "sync"

// Users remembers who signed up, until the app stops.
type Users struct {
	mu     sync.Mutex
	emails []string
}

// Add remembers a new user.
func (u *Users) Add(email string) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.emails = append(u.emails, email)
	return nil
}

// Count returns the number of users.
func (u *Users) Count() int {
	u.mu.Lock()
	defer u.mu.Unlock()
	return len(u.emails)
}
