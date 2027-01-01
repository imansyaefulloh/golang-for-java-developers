// Package counter is a small service for parcels that customers pick up in the shop.
package counter

import (
	"encoding/json"
	"net/http"
	"slices"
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
	var mu sync.Mutex
	came := map[string]time.Time{}
	order := []string{}
	forget := func(number string) {
		delete(came, number)
		order = slices.DeleteFunc(order, func(n string) bool { return n == number })
	}
	locked := func(do func(number string) (status int)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			defer mu.Unlock()
			for number, at := range came {
				if !now().Before(at.Add(keep)) {
					forget(number)
				}
			}
			if status := do(r.PathValue("number")); status != http.StatusOK {
				w.WriteHeader(status)
				return
			}
			json.NewEncoder(w).Encode(order)
		}
	}
	mux := http.NewServeMux()
	mux.Handle("GET /parcels", locked(func(string) int { return http.StatusOK }))
	mux.Handle("PUT /parcels/{number}", locked(func(number string) int {
		if _, found := came[number]; found {
			return http.StatusConflict
		}
		came[number] = now()
		order = append(order, number)
		return http.StatusNoContent
	}))
	mux.Handle("DELETE /parcels/{number}", locked(func(number string) int {
		if _, found := came[number]; !found {
			return http.StatusNotFound
		}
		forget(number)
		return http.StatusNoContent
	}))
	return mux
}
