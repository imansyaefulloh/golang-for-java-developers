// Package history remembers what happened to a parcel.
package history

import "slices"

// Log is the history of one parcel. An empty Log is ready to use.
type Log struct {
	events []string
}

// Add puts an event at the end. If it is the same as the last one,
// nothing changes, because scanners often send an event twice.
func (l *Log) Add(event string) {
	if slices.Contains(l.events, event) {
		return
	}
	l.events = append(l.events, event)
}

// Last returns the latest event, or "" if there is none.
func (l *Log) Last() string {
	if len(l.events) == 0 {
		return ""
	}
	return l.events[len(l.events)-1]
}

// All returns all events, and the oldest comes first. Callers may
// change the result, and the Log stays as it is.
func (l *Log) All() []string {
	return slices.Clone(l.events)
}
