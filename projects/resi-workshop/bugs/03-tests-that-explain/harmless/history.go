package history

import "slices"

// Log is the history of one parcel. An empty Log is ready to use.
type Log struct {
	newest *entry
}

type entry struct {
	event  string
	before *entry
}

// Add puts an event at the end, unless it is the same as the last one.
func (l *Log) Add(event string) {
	if event != l.Last() {
		l.newest = &entry{event, l.newest}
	}
}

// Last returns the latest event, or "" if there is none.
func (l *Log) Last() string {
	if l.newest == nil {
		return ""
	}
	return l.newest.event
}

// All returns all events, and the oldest comes first.
func (l *Log) All() []string {
	var all []string
	for e := l.newest; e != nil; e = e.before {
		all = append(all, e.event)
	}
	slices.Reverse(all)
	return all
}
