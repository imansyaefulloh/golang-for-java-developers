package together

import "sync"

type result struct {
	value string
	err   error
}

// Group runs functions. Its zero value is ready for use.
type Group struct {
	mu      sync.Mutex
	waiting map[string][]chan result
}

// Do runs f and returns its result.
func (g *Group) Do(key string, f func() (string, error)) (string, error) {
	own := make(chan result, 1)
	g.mu.Lock()
	if g.waiting == nil {
		g.waiting = map[string][]chan result{}
	}
	first := len(g.waiting[key]) == 0
	g.waiting[key] = append(g.waiting[key], own)
	g.mu.Unlock()

	if first {
		go func() {
			var r result
			r.value, r.err = f()
			g.mu.Lock()
			defer g.mu.Unlock()
			for _, one := range g.waiting[key] {
				one <- r
			}
			delete(g.waiting, key)
		}()
	}
	r := <-own
	return r.value, r.err
}
