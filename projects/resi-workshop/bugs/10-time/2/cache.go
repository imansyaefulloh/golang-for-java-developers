// Package cache remembers answers for a limited time.
package cache

import "time"

type entry struct {
	value  string
	loaded time.Time
}

// Cache remembers the answers of a slow function. It is for one goroutine.
type Cache struct {
	load    func(key string) (string, error)
	maxAge  time.Duration
	entries map[string]entry
}

// New returns an empty cache in front of load.
func New(maxAge time.Duration, load func(key string) (string, error)) *Cache {
	return &Cache{load, maxAge, map[string]entry{}}
}

// Get returns the answer for a key.
//
//   - An answer that is younger than the maximum age is used again. When it
//     has reached this age, Get loads a new one.
//   - The age counts from when the answer was loaded. Reading doesn't change it.
//   - If loading fails, Get returns the error, and never an old answer. The
//     next call tries again.
func (c *Cache) Get(key string) (string, error) {
	if e, found := c.entries[key]; found && time.Since(e.loaded) < c.maxAge {
		e.loaded = time.Now()
		c.entries[key] = e
		return e.value, nil
	}
	value, err := c.load(key)
	if err != nil {
		return "", err
	}
	c.entries[key] = entry{value, time.Now()}
	return value, nil
}
