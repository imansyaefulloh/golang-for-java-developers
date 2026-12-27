// Package limit limits how many programs one visitor can run. It keeps
// addresses in memory only, and forgets them after a while.
package limit

import (
	"net/netip"
	"sync"
	"time"
)

// Visitors counts the runs of each visitor. It is safe for use by several
// goroutines.
type Visitors struct {
	runs   int
	window time.Duration
	atOnce int

	mu       sync.Mutex
	visitors map[netip.Prefix]*visitor
	cleaned  time.Time
}

type visitor struct {
	started []time.Time // within the window, oldest first
	active  int
}

// New allows a number of runs within a window of time, and at once.
func New(runs int, window time.Duration, atOnce int) *Visitors {
	return &Visitors{runs: runs, window: window, atOnce: atOnce, visitors: map[netip.Prefix]*visitor{}, cleaned: time.Now()}
}

// Start counts a run, and returns a function to call when it ends. If the
// visitor may not run anything now, ok is false and wait says for how long.
func (v *Visitors) Start(address string) (done func(), wait time.Duration, ok bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	now := time.Now()
	v.clean(now)

	who := network(address)
	one := v.visitors[who]
	if one == nil {
		one = &visitor{}
		v.visitors[who] = one
	}
	one.forget(now.Add(-v.window))
	if len(one.started) >= v.runs {
		return nil, one.started[0].Add(v.window).Sub(now), false
	}
	if one.active >= v.atOnce {
		return nil, time.Second, false // Nobody knows when the other runs end.
	}
	one.started = append(one.started, now)
	one.active++
	return sync.OnceFunc(func() {
		v.mu.Lock()
		defer v.mu.Unlock()
		one.active--
	}), 0, true
}

// forget removes the runs that started before a time, or exactly then.
func (one *visitor) forget(before time.Time) {
	old := 0
	for old < len(one.started) && !one.started[old].After(before) {
		old++
	}
	one.started = one.started[old:]
}

// clean forgets visitors that didn't run anything lately.
func (v *Visitors) clean(now time.Time) {
	if now.Sub(v.cleaned) < v.window {
		return
	}
	v.cleaned = now
	for who, one := range v.visitors {
		one.forget(now.Add(-v.window))
		if len(one.started) == 0 && one.active == 0 {
			delete(v.visitors, who)
		}
	}
}

func (v *Visitors) known() int {
	v.mu.Lock()
	defer v.mu.Unlock()
	return len(v.visitors)
}

// network returns what counts as one visitor. With IPv6, a home usually gets a
// whole /64 network. Everything that isn't an address counts as one visitor.
func network(address string) netip.Prefix {
	parsed, err := netip.ParseAddr(address)
	if err != nil {
		return netip.Prefix{}
	}
	parsed = parsed.Unmap().WithZone("")
	bits := 32
	if parsed.Is6() {
		bits = 64
	}
	prefix, _ := parsed.Prefix(bits)
	return prefix
}
