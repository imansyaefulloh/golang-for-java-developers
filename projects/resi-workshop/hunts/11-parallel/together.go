// Package together saves work if several goroutines want the same.
package together

import "sync"

type call struct {
	done  chan struct{} // closed at the end
	value string
	err   error
}

// Group runs functions. Its zero value is ready for use.
type Group struct {
	mu      sync.Mutex
	running map[string]*call
}

// Do runs f and returns its result.
//
//   - If another goroutine is already running a function for the same key, Do
//     waits for it, and returns that result, also if it is an error.
//   - Functions for different keys run at the same time.
//   - Nothing is remembered: after a function has ended, the next Do for its
//     key runs f again.
func (g *Group) Do(key string, f func() (string, error)) (string, error) {
	g.mu.Lock()
	if c, found := g.running[key]; found {
		g.mu.Unlock()
		<-c.done
		return c.value, c.err
	}
	c := &call{done: make(chan struct{})}
	if g.running == nil {
		g.running = map[string]*call{}
	}
	g.running[key] = c
	g.mu.Unlock()

	c.value, c.err = f()

	g.mu.Lock()
	delete(g.running, key)
	g.mu.Unlock()
	close(c.done)
	return c.value, c.err
}
