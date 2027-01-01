// Package counter is a small service for parcels that customers pick up in the shop.
package counter

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

// keep is how long a parcel waits. Then the courier takes it back.
const keep = 7 * 24 * time.Hour

// New returns the service. Usually, now is time.Now.
//
//   - PUT /parcels/{number} puts a parcel on the shelf: status 204, or 409 if it
//     is already there.
//   - DELETE /parcels/{number} gives it to the customer: 204, or 404 if it
//     isn't there.
//   - GET /parcels returns a JSON list of the numbers, the one that came first
//     at the start. An empty shelf is an empty list.
//
// Seven days after it came, a parcel isn't on the shelf any more, for none of
// the three. It can come again later. Several goroutines can use the service.
func New(now func() time.Time) http.Handler {
	s := &shelf{now: now}
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /parcels/{number}", s.put)
	mux.HandleFunc("DELETE /parcels/{number}", s.remove)
	mux.HandleFunc("GET /parcels", s.list)
	return mux
}

type item struct {
	number string
	came   time.Time
}

type shelf struct {
	now   func() time.Time
	mu    sync.Mutex
	items []item
}

// clean removes parcels that waited too long. The caller holds the mutex.
func (s *shelf) clean() {
	for len(s.items) > 0 && s.now().Sub(s.items[0].came) >= keep {
		s.items = s.items[1:]
	}
}

func (s *shelf) find(number string) int {
	for i, item := range s.items {
		if item.number == number {
			return i
		}
	}
	return -1
}

func (s *shelf) put(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clean()
	number := r.PathValue("number")
	if i := s.find(number); i >= 0 {
		s.items[i].came = s.now()
		http.Error(w, "already on the shelf", http.StatusConflict)
		return
	}
	s.items = append(s.items, item{number, s.now()})
	w.WriteHeader(http.StatusNoContent)
}

func (s *shelf) remove(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clean()
	i := s.find(r.PathValue("number"))
	if i < 0 {
		http.Error(w, "not on the shelf", http.StatusNotFound)
		return
	}
	s.items = append(s.items[:i:i], s.items[i+1:]...)
	w.WriteHeader(http.StatusNoContent)
}

func (s *shelf) list(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clean()
	numbers := []string{}
	for _, item := range s.items {
		numbers = append(numbers, item.number)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(numbers)
}
