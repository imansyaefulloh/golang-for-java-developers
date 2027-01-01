package cache

import (
	"errors"
	"fmt"
	"testing"
	"testing/synctest"
	"time"
)

// counter answers with the key and the number of the call, or with an error.
type counter struct {
	calls int
	err   error
}

func (c *counter) load(key string) (string, error) {
	c.calls++
	return fmt.Sprintf("%s%d", key, c.calls), c.err
}

func check(t *testing.T, c *Cache, key, want string) {
	t.Helper()
	got, err := c.Get(key)
	if got != want || err != nil {
		t.Errorf("after %v: Get(%q) = %q, %v, want %q", time.Since(start), key, got, err, want)
	}
}

// A test with synctest always starts at this time.
var start = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

func TestAge(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var source counter
		c := New(time.Minute, source.load)
		check(t, c, "a", "a1")
		check(t, c, "b", "b2")
		time.Sleep(40 * time.Second)
		check(t, c, "a", "a1")
		time.Sleep(20*time.Second - 1)
		check(t, c, "a", "a1")
		time.Sleep(1)
		check(t, c, "a", "a3")
	})
}

func TestErrors(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		broken := errors.New("no answer")
		var source counter
		c := New(time.Minute, source.load)
		check(t, c, "a", "a1")

		time.Sleep(time.Minute)
		source.err = broken
		if got, err := c.Get("a"); !errors.Is(err, broken) {
			t.Errorf("Get = %q, %v, want the error %v", got, err, broken)
		}
		source.err = nil
		check(t, c, "a", "a3")
	})
}
