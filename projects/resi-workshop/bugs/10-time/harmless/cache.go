package cache

import (
	"maps"
	"time"
)

// Cache remembers the answers of a slow function.
type Cache struct {
	load    func(key string) (string, error)
	maxAge  time.Duration
	values  map[string]string
	expires map[string]time.Time
}

// New returns an empty cache in front of load.
func New(maxAge time.Duration, load func(key string) (string, error)) *Cache {
	return &Cache{load, maxAge, map[string]string{}, map[string]time.Time{}}
}

// Get returns the answer for a key.
func (c *Cache) Get(key string) (string, error) {
	now := time.Now()
	maps.DeleteFunc(c.expires, func(_ string, at time.Time) bool { return !now.Before(at) })
	if _, fresh := c.expires[key]; fresh {
		return c.values[key], nil
	}
	value, err := c.load(key)
	if err == nil {
		c.values[key], c.expires[key] = value, time.Now().Add(c.maxAge)
		return value, nil
	}
	return "", err
}
